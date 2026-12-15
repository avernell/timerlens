package report

import (
	"bytes"
	"github.com/avernell/timerlens/internal/diagnose"
	"github.com/avernell/timerlens/internal/snapshot"
	"strings"
	"testing"
)

func TestEscapeJournalMessage(t *testing.T) {
	var b bytes.Buffer
	r := diagnose.Report{Snapshot: snapshot.Snapshot{Journal: &snapshot.Journal{MessagesIncluded: true, Entries: []snapshot.JournalEntry{{Message: "hello\x1b[31m\nforged"}}}}}
	if e := Text(&b, r); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(b.String(), "\x1b") || strings.Contains(b.String(), "\nforged") {
		t.Fatal("raw controls in output")
	}
}
