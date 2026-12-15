package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type runner struct{ n int }

func (r *runner) Run(_ context.Context, args ...string) ([]byte, error) {
	r.n++
	if r.n == 1 {
		return []byte("Id=x.timer\nLoadState=loaded\nActiveState=active\nUnit=x.service\n"), nil
	}
	return []byte("Id=x.service\nLoadState=loaded\nActiveState=failed\nResult=timeout\n"), nil
}
func TestCLI(t *testing.T) {
	for _, c := range []struct {
		args     []string
		code     int
		calls    int
		contains string
	}{{[]string{"--version"}, 0, 0, Version}, {[]string{"rules"}, 0, 0, "TL011"}, {[]string{"explain", "x.timer", "--user"}, 0, 2, "TL011"}, {[]string{"explain", "--json", "x.timer"}, 0, 2, "schema_version"}, {[]string{"explain", "*.timer"}, 2, 0, ""}, {[]string{"explain", "x.timer", "--bad"}, 2, 0, ""}, {[]string{}, 2, 0, ""}} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			var out, err bytes.Buffer
			r := &runner{}
			if n := Run(c.args, &out, &err, r); n != c.code || r.n != c.calls || !strings.Contains(out.String(), c.contains) {
				t.Fatalf("code=%d calls=%d output=%s error=%s", n, r.n, out.String(), err.String())
			}
			if c.contains == "schema_version" && !json.Valid(out.Bytes()) {
				t.Fatal("invalid JSON")
			}
		})
	}
}

func TestJournalFlags(t *testing.T) {
	for _, c := range []struct {
		args       []string
		code       int
		hasJournal bool
	}{{[]string{"explain", "x.timer", "--no-journal"}, 0, false}, {[]string{"explain", "x.timer", "--journal-messages"}, 0, true}, {[]string{"explain", "x.timer", "--no-journal", "--journal-messages"}, 2, false}} {
		var out, err bytes.Buffer
		r := &runner{}
		args := append(c.args, "--json")
		if code := Run(args, &out, &err, r); code != c.code {
			t.Fatal(code, err.String())
		}
		if strings.Contains(out.String(), `"journal":`) != c.hasJournal {
			t.Fatal(out.String())
		}
	}
}
