package report

import (
	"encoding/json"
	"fmt"
	"github.com/avernell/timerlens/internal/diagnose"
	"github.com/avernell/timerlens/internal/snapshot"
	"io"
)

func JSON(w io.Writer, r diagnose.Report) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(r)
}
func Text(w io.Writer, r diagnose.Report) error {
	if _, err := fmt.Fprintf(w, "TimerLens / %s (%s)\nTarget: %q\n\n", r.Snapshot.Timer, r.Snapshot.Scope, r.Snapshot.Target); err != nil {
		return err
	}
	for _, f := range r.Findings {
		fmt.Fprintf(w, "[%s] %s: %s\n", f.Severity, f.Code, f.Message)
		for _, e := range f.Evidence {
			fmt.Fprintf(w, "  %q: %s=%q\n", e.Unit, e.Property, e.Value)
		}
		if f.Advice != "" {
			fmt.Fprintf(w, "  Next: %s\n", f.Advice)
		}
	}
	for _, v := range r.Snapshot.Warnings {
		fmt.Fprintf(w, "[collection warning] %q\n", v)
	}
	for _, sample := range []struct {
		label string
		j     *snapshot.Journal
	}{{"Journal", r.Snapshot.Journal}, {"Manager journal (context only)", r.Snapshot.ManagerJournal}} {
		if j := sample.j; j != nil {
			fmt.Fprintf(w, "\n%s: %s (%d visible records; limit %d)\n", sample.label, j.Status, len(j.Entries), j.Limit)
			fmt.Fprintf(w, "  %q\n", j.Detail)
			if j.InvocationID != "" {
				fmt.Fprintf(w, "  Invocation: %q\n", j.InvocationID)
			}
			if j.MessagesIncluded {
				for _, e := range j.Entries {
					fmt.Fprintf(w, "  %s %q\n", e.TimestampUSec, e.Message)
				}
			}
		}
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No findings from implemented rules; this is not proof of successful execution.")
	}
	_, err := fmt.Fprintln(w, "\nSnapshot only. No system changes performed.")
	return err
}
