package collector

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/avernell/timerlens/internal/snapshot"
)

const testID = "0123456789abcdef0123456789abcdef"
const testBoot = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func record(t *testing.T, changes map[string]any) string {
	t.Helper()
	m := map[string]any{"_SYSTEMD_INVOCATION_ID": testID, "_SYSTEMD_UNIT": "x.service", "_SYSTEMD_USER_UNIT": "x.service", "_BOOT_ID": testBoot, "__REALTIME_TIMESTAMP": "1700000000000000", "PRIORITY": "3", "MESSAGE": "private\x1b[31m"}
	for k, v := range changes {
		m[k] = v
	}
	b, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	return string(b) + "\n"
}
func TestJournalParsing(t *testing.T) {
	good := record(t, nil)
	for _, c := range []struct {
		name, data           string
		user, messages, fail bool
		count                int
	}{
		{"system", good, false, false, false, 1}, {"user", good, true, true, false, 1}, {"empty", "", false, false, false, 0},
		{"bad json", "{bad", false, false, true, 0}, {"null", "null", false, false, true, 0},
		{"stale id", record(t, map[string]any{"_SYSTEMD_INVOCATION_ID": testBoot}), false, false, true, 0},
		{"untrusted id", record(t, map[string]any{"_SYSTEMD_INVOCATION_ID": nil, "INVOCATION_ID": testID}), false, false, true, 0},
		{"wrong system unit", record(t, map[string]any{"_SYSTEMD_UNIT": "y.service"}), false, false, true, 0},
		{"wrong user unit", record(t, map[string]any{"_SYSTEMD_USER_UNIT": "y.service"}), true, false, true, 0},
		{"array id", record(t, map[string]any{"_SYSTEMD_INVOCATION_ID": []string{testID, testBoot}}), false, false, true, 0},
		{"missing timestamp", record(t, map[string]any{"__REALTIME_TIMESTAMP": nil}), false, false, true, 0},
		{"mixed boots", good + record(t, map[string]any{"_BOOT_ID": testID}), false, false, true, 0},
		{"too many", strings.Repeat(good, JournalLimit+1), false, false, true, 0},
		{"too large", strings.Repeat("a", maxJournalBytes+1), false, false, true, 0},
		{"invalid priority", record(t, map[string]any{"PRIORITY": "9"}), false, false, false, 1},
		{"binary message", record(t, map[string]any{"MESSAGE": []int{1, 2}}), false, true, false, 1},
		{"long message", record(t, map[string]any{"MESSAGE": strings.Repeat("é", 2000)}), false, true, false, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			entries, e := parseJournal([]byte(c.data), c.user, "x.service", testID, c.messages)
			if (e != nil) != c.fail || len(entries) != c.count {
				t.Fatalf("%v %v", entries, e)
			}
			if len(entries) > 0 {
				v := entries[0]
				if !c.messages && v.Message != "" {
					t.Fatal("message leak")
				}
				if c.name == "user" && v.Message == "" {
					t.Fatal("missing message")
				}
				if c.name == "invalid priority" && v.Priority != nil {
					t.Fatal("invalid priority accepted")
				}
				if c.name == "long message" && len(v.Message) > 2060 {
					t.Fatal("message too long")
				}
			}
		})
	}
}

type journalFake struct {
	fake
	journal      []byte
	journalErr   error
	journalCalls [][]string
}

func (f *journalFake) RunJournal(_ context.Context, args ...string) ([]byte, error) {
	f.journalCalls = append(f.journalCalls, args)
	return f.journal, f.journalErr
}
func TestAttachJournal(t *testing.T) {
	props := "Id=x.service\nLoadState=loaded\nActiveState=failed\nInvocationID=" + testID + "\n"
	for _, c := range []struct {
		name, id, after, data, status string
		err                           bool
		user, messages                bool
	}{
		{"matched", testID, props, record(t, nil), "matched", false, false, false},
		{"user messages", testID, props, record(t, nil), "matched", false, true, true},
		{"no entries", testID, props, "", "no-visible-entries", false, false, false},
		{"no id", "", props, "", "no-invocation", false, false, false},
		{"zero id", strings.Repeat("0", 32), props, "", "no-invocation", false, false, false},
		{"error", testID, props, "", "unavailable", true, false, false},
		{"bad record", testID, props, "bad", "unavailable", false, false, false},
		{"new invocation", testID, strings.ReplaceAll(props, testID, testBoot), record(t, nil), "state-changed", false, false, false},
		{"new state", testID, strings.ReplaceAll(props, "failed", "active"), record(t, nil), "state-changed", false, false, false},
		{"recheck unavailable", testID, "", record(t, nil), "unavailable", false, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &journalFake{fake: fake{data: []string{c.after}}, journal: []byte(c.data)}
			if c.err {
				f.journalErr = errors.New("denied")
			}
			s := snapshot.Snapshot{Target: "alias.service", TargetProperties: snapshot.Properties{"Id": "x.service", "LoadState": "loaded", "ActiveState": "failed", "InvocationID": c.id}}
			AttachJournal(context.Background(), f, c.user, &s, c.messages)
			if s.Journal.Status != c.status {
				t.Fatalf("%+v", s.Journal)
			}
			if c.status != "matched" && len(s.Journal.Entries) != 0 {
				t.Fatal("unmatched records retained")
			}
			if c.status == "no-invocation" {
				if len(f.journalCalls) != 0 {
					t.Fatal("queried invalid id")
				}
				return
			}
			args := strings.Join(f.journalCalls[0], " ")
			if !strings.Contains(args, "_SYSTEMD_INVOCATION_ID="+testID) || !strings.Contains(args, "--boot=0") || !strings.Contains(args, "--lines=40") {
				t.Fatal(args)
			}
			if c.user && !strings.Contains(args, "--user-unit=x.service") {
				t.Fatal(args)
			}
			if !c.user && !strings.Contains(args, "--unit=x.service") {
				t.Fatal(args)
			}
			if strings.Contains(args, ",MESSAGE") != c.messages {
				t.Fatal(args)
			}
		})
	}
}
func TestBoundedBuffer(t *testing.T) {
	var b boundedBuffer
	if _, e := b.Write(make([]byte, maxJournalBytes)); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Write([]byte("x")); e == nil {
		t.Fatal("limit not enforced")
	}
}
