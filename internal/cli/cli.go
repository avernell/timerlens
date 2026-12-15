package cli

import (
	"context"
	"fmt"
	"github.com/avernell/timerlens/internal/collector"
	"github.com/avernell/timerlens/internal/diagnose"
	"github.com/avernell/timerlens/internal/report"
	"io"
	"strings"
	"time"
)

const Version = "0.1.0-dev.7"
const usage = "Usage: timerlens explain UNIT.timer [--user] [--json] [--no-journal | --journal-messages]\n       timerlens rules | --version | --help"

func Run(args []string, out, errout io.Writer, runner collector.Runner) int {
	fail := func(msg string, code int) int { fmt.Fprintln(errout, msg); return code }
	if len(args) == 0 {
		return fail(usage, 2)
	}
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			fmt.Fprintln(out, usage)
			return 0
		case "--version":
			fmt.Fprintln(out, Version)
			return 0
		case "rules":
			for _, r := range diagnose.Rules {
				fmt.Fprintf(out, "%s  %s\n", r.Code, r.Description)
			}
			return 0
		}
	}
	if args[0] != "explain" {
		return fail(usage, 2)
	}
	var unit string
	var user, jsonOut, noJournal, messages bool
	for _, a := range args[1:] {
		switch a {
		case "--user":
			user = true
		case "--json":
			jsonOut = true
		case "--no-journal":
			noJournal = true
		case "--journal-messages":
			messages = true
		default:
			if unit != "" || strings.HasPrefix(a, "-") {
				return fail(usage, 2)
			}
			unit = a
		}
	}
	if !collector.ValidUnit(unit) || !strings.HasSuffix(unit, ".timer") {
		return fail("Expected a literal .timer unit name", 2)
	}
	if noJournal && messages {
		return fail("Conflicting journal options", 2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s, err := collector.Collect(ctx, runner, user, unit)
	if err != nil {
		return fail(err.Error(), 3)
	}
	if !noJournal {
		collector.AttachJournal(ctx, runner, user, &s, messages)
		collector.AttachManagerJournal(ctx, runner, user, &s, messages)
	}
	r := diagnose.Evaluate(s)
	if jsonOut {
		err = report.JSON(out, r)
	} else {
		err = report.Text(out, r)
	}
	if err != nil {
		return fail(err.Error(), 3)
	}
	return 0
}
