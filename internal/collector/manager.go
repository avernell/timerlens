package collector

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/avernell/timerlens/internal/snapshot"
)

// Manager fields (UNIT/INVOCATION_ID etc.) are client-supplied. Constrain
// provenance using journal-assigned metadata; user-manager records remain
// contextual candidates, not authoritative evidence of a failure or trigger.
func managerFilters(user bool, uid int, unit, id string) []string {
	if user {
		return []string{"_UID=" + strconv.Itoa(uid), "_SYSTEMD_UNIT=user@" + strconv.Itoa(uid) + ".service", "_COMM=systemd", "USER_UNIT=" + unit, "USER_INVOCATION_ID=" + id}
	}
	return []string{"_PID=1", "_UID=0", "UNIT=" + unit, "INVOCATION_ID=" + id}
}
func managerArgs(user bool, uid int, unit, id string, messages bool) []string {
	fields := "_PID,_UID,_SYSTEMD_UNIT,_COMM,UNIT,USER_UNIT,INVOCATION_ID,USER_INVOCATION_ID,PRIORITY"
	if messages {
		fields += ",MESSAGE"
	}
	args := []string{"--no-pager", "--boot=0", "--output=json", "--lines=" + strconv.Itoa(JournalLimit), "--output-fields=" + fields, "--quiet"}
	// --user can omit user-manager records stored in the system journal. Use
	// default visible journals for the user case, with explicit UID constraints.
	if !user {
		args = append(args, "--system")
	}
	return append(args, managerFilters(user, uid, unit, id)...)
}
func parseManager(data []byte, user bool, uid int, unit, id string, messages bool) ([]snapshot.JournalEntry, error) {
	return parseRecords(data, messages, func(str func(string) string) bool {
		for _, filter := range managerFilters(user, uid, unit, id) {
			k, v, _ := strings.Cut(filter, "=")
			if str(k) != v {
				return false
			}
		}
		return true
	})
}
func AttachManagerJournal(ctx context.Context, r Runner, user bool, s *snapshot.Snapshot, messages bool) {
	j := &snapshot.Journal{Status: "unavailable", Limit: JournalLimit, MessagesIncluded: messages}
	s.ManagerJournal = j
	if s.Journal == nil || s.Journal.Status == "state-changed" {
		j.Detail = "No stable initial process sample; manager query skipped."
		return
	}
	if !s.TargetProperties.Is("LoadState", "loaded") || !ValidUnit(s.Target) || !ValidUnit(s.TargetProperties["Id"]) {
		j.Detail = "Target state unavailable."
		return
	}
	id := strings.ToLower(s.TargetProperties["InvocationID"])
	if !validID(id) {
		j.Status = "no-invocation"
		j.Detail = "No valid invocation ID in observed target state."
		return
	}
	j.InvocationID = id
	jr, ok := r.(JournalRunner)
	if !ok {
		j.Detail = "Journal reader unavailable."
		return
	}
	unit := s.TargetProperties["Id"]
	uid := os.Getuid()
	data, err := jr.RunJournal(ctx, managerArgs(user, uid, unit, id, messages)...)
	if err != nil {
		j.Detail = fmt.Sprintf("Manager journal query failed: %v", err)
		return
	}
	entries, err := parseManager(data, user, uid, unit, id, messages)
	if err != nil {
		j.Detail = err.Error()
		return
	}
	p, err := read(ctx, r, user, s.Target, targetKeys)
	if err != nil {
		j.Detail = "Could not recheck target state after manager query."
		return
	}
	for _, key := range []string{"Id", "LoadState", "InvocationID", "ActiveState", "SubState", "Result", "ExecMainCode", "ExecMainStatus", "ExecMainStartTimestamp", "ExecMainExitTimestamp"} {
		if p[key] != s.TargetProperties[key] {
			j.Status = "state-changed"
			j.Detail = "Target state changed; both samples discarded."
			s.Journal.Entries = nil
			s.Journal.Status = "state-changed"
			s.Journal.Detail = j.Detail
			return
		}
	}
	if len(entries) > 0 && len(s.Journal.Entries) > 0 && !strings.EqualFold(entries[0].BootID, s.Journal.Entries[0].BootID) {
		j.Detail = "Process and manager boot IDs differ; manager sample discarded."
		return
	}
	j.Entries = entries
	if len(entries) == 0 {
		j.Status = "no-visible-entries"
		j.Detail = "No matching visible manager records; absence proves nothing."
		return
	}
	j.Status = "matched"
	j.Detail = "Contextual manager records matching unit and invocation; neither causal evidence nor proof of trigger."
}
