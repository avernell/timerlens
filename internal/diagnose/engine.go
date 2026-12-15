// Package diagnose evaluates explicit observations. It makes no system calls.
package diagnose

import (
	"github.com/avernell/timerlens/internal/snapshot"
	"strings"
)

type Evidence struct {
	Unit     string `json:"unit"`
	Property string `json:"property"`
	Value    string `json:"value"`
}
type Finding struct {
	Code     string     `json:"code"`
	Severity string     `json:"severity"`
	Message  string     `json:"message"`
	Evidence []Evidence `json:"evidence,omitempty"`
	Advice   string     `json:"advice,omitempty"`
}
type Report struct {
	SchemaVersion int               `json:"schema_version"`
	Snapshot      snapshot.Snapshot `json:"snapshot"`
	Findings      []Finding         `json:"findings"`
}
type Rule struct {
	Code        string
	Description string
}

var Rules = []Rule{
	{"TL001", "Timer not enabled through unit-file installation"},
	{"TL002", "Timer not currently active"},
	{"TL003", "Target unit not found"},
	{"TL004", "Target currently failed"},
	{"TL005", "Target reports an execution-stage failure"},
	{"TL006", "Target already active"},
	{"TL007", "Active service with RemainAfterExit"},
	{"TL010", "Target condition not satisfied at recorded evaluation"},
	{"TL011", "Failed service reports timeout"},
	{"TL012", "Unit requests daemon reload"},
	{"TL013", "Target reports start-limit-hit"},
	{"TL014", "Insufficient observations"},
	{"TL015", "Timer unit not found or not loaded"},
	{"TL016", "Timer currently failed"},
}

func Evaluate(s snapshot.Snapshot) Report {
	r := Report{SchemaVersion: 1, Snapshot: s, Findings: []Finding{}}
	t, p := s.TimerProperties, s.TargetProperties
	ev := func(unit string, props snapshot.Properties, key string) Evidence {
		return Evidence{unit, key, props[key]}
	}
	te := func(key string) Evidence { return ev(s.Timer, t, key) }
	pe := func(key string) Evidence { return ev(s.Target, p, key) }
	add := func(code, sev, msg, advice string, e ...Evidence) {
		r.Findings = append(r.Findings, Finding{code, sev, msg, e, advice})
	}
	unknown := func(msg string) {
		add("TL014", "unknown", msg, "Inspect systemctl show and the journal for the affected unit.")
	}
	if t["LoadState"] == "" {
		unknown("Timer load state unavailable.")
		return r
	}
	if !t.Is("LoadState", "loaded") {
		add("TL015", "error", "Timer is not loaded; inspect its load state.", "Check the unit name and configuration.", te("LoadState"))
		return r
	}
	if t.Is("UnitFileState", "disabled") {
		add("TL001", "info", "Timer unit file is disabled; this does not prove it cannot run.", "Check how this timer is activated.", te("UnitFileState"))
	}
	switch t["ActiveState"] {
	case "inactive":
		add("TL002", "warning", "Timer is currently inactive.", "Check whether it is intended to be running.", te("ActiveState"))
	case "failed":
		add("TL016", "error", "Timer is currently failed.", "Inspect the timer journal.", te("ActiveState"))
	case "":
		unknown("Timer active state unavailable.")
	}
	if t.Is("NeedDaemonReload", "yes") {
		add("TL012", "warning", "Timer configuration may be out of date in the manager.", "Review changes before reloading systemd.", te("NeedDaemonReload"))
	}
	if p["LoadState"] == "" {
		unknown("Target state unavailable; target failures cannot be evaluated.")
		return r
	}
	if p.Is("LoadState", "not-found") {
		add("TL003", "error", "Target unit was not found.", "Check the timer Unit= setting and target file.", pe("LoadState"))
		return r
	}
	if !p.Is("LoadState", "loaded") {
		unknown("Target is not loaded; execution findings are unavailable.")
		return r
	}
	if p.Is("NeedDaemonReload", "yes") {
		add("TL012", "warning", "Target configuration may be out of date in the manager.", "Review changes before reloading systemd.", pe("NeedDaemonReload"))
	}
	if p.Is("ActiveState", "active") {
		add("TL006", "info", "Target is active; a timer does not restart an already-active target.", "Check whether the target is intended to remain active.", pe("ActiveState"))
		if strings.HasSuffix(s.Target, ".service") && p.Is("RemainAfterExit", "yes") {
			add("TL007", "warning", "Active service has RemainAfterExit=yes; subsequent timer elapses may not start it again.", "Review whether the service should return to inactive after completion.", pe("ActiveState"), pe("RemainAfterExit"))
		}
	}
	if p.Is("ActiveState", "failed") {
		add("TL004", "error", "Target is currently failed; the triggering source is not established.", "Inspect target journal for the failed invocation.", pe("ActiveState"))
		if strings.HasSuffix(s.Target, ".service") {
			if p.Is("Result", "exit-code") && p.Is("ExecMainCode", "1") && p.Is("ExecMainStatus", "203") {
				add("TL005", "warning", "Main process reports status 203/EXEC; this is consistent with an execution failure, but does not identify the exact cause.", "Inspect the journal, executable path, interpreter and permissions.", pe("Result"), pe("ExecMainCode"), pe("ExecMainStatus"))
			}
			if p.Is("Result", "timeout") {
				add("TL011", "error", "Failed service reports a timeout; the specific phase is unknown.", "Inspect service journal and timeout settings.", pe("ActiveState"), pe("Result"))
			}
			if p.Is("Result", "start-limit-hit") {
				add("TL013", "error", "Failed service reports that its start limit was hit.", "Investigate repeated starts and the initial failure.", pe("ActiveState"), pe("Result"))
			}
		}
	}
	if p.Is("ConditionResult", "no") && p["ConditionTimestamp"] != "" && p["ConditionTimestamp"] != "n/a" && p["ConditionTimestamp"] != "0" {
		add("TL010", "info", "A recorded condition evaluation was unsuccessful; its link to a timer trigger is not established.", "Inspect the target conditions and the evaluation timestamp.", pe("ConditionResult"), pe("ConditionTimestamp"))
	}
	if p["ActiveState"] == "" {
		unknown("Target active state unavailable.")
	}
	if strings.HasSuffix(s.Target, ".service") && p.Is("ActiveState", "failed") && p["Result"] == "" {
		unknown("Failed service result unavailable.")
	}
	return r
}
