package collector

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/avernell/timerlens/internal/snapshot"
)

const JournalLimit = 40
const maxJournalBytes = 1 << 20

var hexID = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)

func validID(s string) bool { return hexID.MatchString(s) && s != strings.Repeat("0", 32) }

type JournalRunner interface {
	RunJournal(context.Context, ...string) ([]byte, error)
}

// boundedBuffer prevents an unexpected subprocess output from consuming unlimited memory.
type boundedBuffer struct{ buf bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > maxJournalBytes-b.buf.Len() {
		return 0, errors.New("journal output exceeded byte limit")
	}
	return b.buf.Write(p)
}
func (Systemctl) RunJournal(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "journalctl", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "SYSTEMD_COLORS=0", "SYSTEMD_PAGER=cat")
	var out boundedBuffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.buf.Bytes(), nil
}

func journalArgs(user bool, unit, id string, messages bool) []string {
	fields := "_SYSTEMD_INVOCATION_ID,_SYSTEMD_UNIT,_SYSTEMD_USER_UNIT,PRIORITY"
	if messages {
		fields += ",MESSAGE"
	}
	args := []string{"--no-pager", "--boot=0", "--output=json", "--lines=" + strconv.Itoa(JournalLimit), "--output-fields=" + fields, "--quiet"}
	if user {
		args = append(args, "--user", "--user-unit="+unit)
	} else {
		args = append(args, "--system", "--unit="+unit)
	}
	return append(args, "_SYSTEMD_INVOCATION_ID="+id)
}

// Only trusted journal metadata establishes membership. MESSAGE and PRIORITY are
// descriptive, potentially client-controlled fields, never causal evidence.
func parseJournal(data []byte, user bool, unit, id string, messages bool) ([]snapshot.JournalEntry, error) {
	field := "_SYSTEMD_UNIT"
	if user {
		field = "_SYSTEMD_USER_UNIT"
	}
	return parseRecords(data, messages, func(str func(string) string) bool {
		return strings.EqualFold(str("_SYSTEMD_INVOCATION_ID"), id) && str(field) == unit
	})
}

func parseRecords(data []byte, messages bool, matches func(func(string) string) bool) ([]snapshot.JournalEntry, error) {
	if len(data) > maxJournalBytes {
		return nil, errors.New("journal output exceeded byte limit")
	}
	entries := []snapshot.JournalEntry{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), maxJournalBytes)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(line, &raw); err != nil || raw == nil {
			return nil, errors.New("invalid journal JSON record")
		}
		str := func(key string) string {
			var s string
			if json.Unmarshal(raw[key], &s) != nil {
				return ""
			}
			return s
		}
		if !matches(str) {
			return nil, errors.New("journal record did not match invocation and unit")
		}
		ts, boot := str("__REALTIME_TIMESTAMP"), str("_BOOT_ID")
		if n, e := strconv.ParseUint(ts, 10, 64); e != nil || n == 0 || !validID(boot) {
			return nil, errors.New("missing or invalid journal provenance")
		}
		if len(entries) > 0 && !strings.EqualFold(entries[0].BootID, boot) {
			return nil, errors.New("mixed journal boot IDs")
		}
		e := snapshot.JournalEntry{TimestampUSec: ts, BootID: boot}
		if n, err := strconv.Atoi(str("PRIORITY")); err == nil && n >= 0 && n <= 7 {
			e.Priority = &n
		}
		if messages {
			e.Message = str("MESSAGE")
			if len(e.Message) > 2048 {
				e.Message = e.Message[:2048]
				for !utf8.ValidString(e.Message) {
					e.Message = e.Message[:len(e.Message)-1]
				}
				e.Message += " [truncated]"
			}
		}
		entries = append(entries, e)
		if len(entries) > JournalLimit {
			return nil, errors.New("journal record limit exceeded")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// AttachJournal is optional and never upgrades a state finding into a causal claim.
// Re-read target after query; reject sample if invocation/state changed meanwhile.
func AttachJournal(ctx context.Context, r Runner, user bool, s *snapshot.Snapshot, messages bool) {
	j := &snapshot.Journal{Status: "unavailable", Limit: JournalLimit, MessagesIncluded: messages}
	s.Journal = j
	if !s.TargetProperties.Is("LoadState", "loaded") || !ValidUnit(s.Target) {
		j.Detail = "Target state unavailable."
		return
	}
	// Canonical Id is used for aliases, rather than the timer's possibly aliased Unit.
	unit := s.TargetProperties["Id"]
	if !ValidUnit(unit) {
		j.Detail = "Canonical target ID unavailable."
		return
	}
	id := strings.ToLower(s.TargetProperties["InvocationID"])
	if !validID(id) {
		j.Status = "no-invocation"
		j.Detail = "No valid invocation ID in the observed target state."
		return
	}
	j.InvocationID = id
	jr, ok := r.(JournalRunner)
	if !ok {
		j.Detail = "Journal reader unavailable."
		return
	}
	data, err := jr.RunJournal(ctx, journalArgs(user, unit, id, messages)...)
	if err != nil {
		j.Detail = fmt.Sprintf("Journal query failed: %v", err)
		return
	}
	entries, err := parseJournal(data, user, unit, id, messages)
	if err != nil {
		j.Detail = err.Error()
		return
	}
	p, err := read(ctx, r, user, s.Target, targetKeys)
	if err != nil {
		j.Detail = "Could not recheck target state after journal query."
		return
	}
	for _, key := range []string{"Id", "LoadState", "InvocationID", "ActiveState", "SubState", "Result", "ExecMainCode", "ExecMainStatus", "ExecMainStartTimestamp", "ExecMainExitTimestamp"} {
		if p[key] != s.TargetProperties[key] {
			j.Status = "state-changed"
			j.Detail = "Target state changed during collection; sample discarded."
			return
		}
	}
	j.Entries = entries
	if len(entries) == 0 {
		j.Status = "no-visible-entries"
		j.Detail = "No matching visible records in this boot; absence is not proof of no execution."
		return
	}
	j.Status = "matched"
	j.Detail = "Bounded sample of target process records for the observed invocation; triggering source not established."
}
