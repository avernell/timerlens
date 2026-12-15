package collector

import (
	"context"
	"github.com/avernell/timerlens/internal/snapshot"
	"os"
	"strconv"
	"strings"
	"testing"
)

func managerRecord(t *testing.T, user bool, uid int, extra map[string]any) string {
	fields := map[string]any{}
	for _, f := range managerFilters(user, uid, "x.service", testID) {
		k, v, _ := strings.Cut(f, "=")
		fields[k] = v
	}
	for k, v := range extra {
		fields[k] = v
	}
	return record(t, fields)
}
func TestManagerParsing(t *testing.T) {
	for _, c := range []struct {
		name  string
		user  bool
		extra map[string]any
		ok    bool
	}{
		{"system", false, nil, true}, {"user", true, nil, true}, {"pid spoof", false, map[string]any{"_PID": "99"}, false}, {"wrong uid", true, map[string]any{"_UID": "999"}, false}, {"wrong manager cgroup", true, map[string]any{"_SYSTEMD_UNIT": "other.service"}, false}, {"wrong comm", true, map[string]any{"_COMM": "bash"}, false}, {"wrong invocation", true, map[string]any{"USER_INVOCATION_ID": testBoot}, false}, {"wrong unit", false, map[string]any{"UNIT": "y.service"}, false}, {"array field", true, map[string]any{"USER_UNIT": []string{"x.service", "y.service"}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := parseManager([]byte(managerRecord(t, c.user, 1000, c.extra)), c.user, 1000, "x.service", testID, false)
			if (err == nil) != c.ok {
				t.Fatal(e, err)
			}
			if c.ok && (len(e) != 1 || e[0].Message != "") {
				t.Fatal(e)
			}
		})
	}
}
func TestManagerAttach(t *testing.T) {
	props := "Id=x.service\nLoadState=loaded\nActiveState=failed\nInvocationID=" + testID + "\n"
	for _, c := range []struct{ name, after, data, status string }{
		{"matched", props, managerRecord(t, true, os.Getuid(), nil), "matched"}, {"empty", props, "", "no-visible-entries"}, {"bad", props, "bad", "unavailable"}, {"changed", strings.ReplaceAll(props, testID, testBoot), managerRecord(t, true, os.Getuid(), nil), "state-changed"}, {"recheck", "", managerRecord(t, true, os.Getuid(), nil), "unavailable"}, {"boot conflict", props, managerRecord(t, true, os.Getuid(), map[string]any{"_BOOT_ID": testID}), "unavailable"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &journalFake{fake: fake{data: []string{c.after}}, journal: []byte(c.data)}
			s := snapshot.Snapshot{Target: "x.service", TargetProperties: parse([]byte(props)), Journal: &snapshot.Journal{Status: "matched", Entries: []snapshot.JournalEntry{{BootID: testBoot}}}}
			AttachManagerJournal(context.Background(), f, true, &s, false)
			if s.ManagerJournal.Status != c.status {
				t.Fatal(s.ManagerJournal)
			}
			if c.status != "matched" && len(s.ManagerJournal.Entries) != 0 {
				t.Fatal("retained invalid records")
			}
			if c.name == "changed" && (s.Journal.Status != "state-changed" || len(s.Journal.Entries) != 0) {
				t.Fatal("old process records retained")
			}
			a := strings.Join(f.journalCalls[0], " ")
			if !strings.Contains(a, "_UID="+strconv.Itoa(os.Getuid())) || strings.Contains(a, ",MESSAGE") {
				t.Fatal(a)
			}
		})
	}
}
