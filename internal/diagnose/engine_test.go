package diagnose

import (
	"github.com/avernell/timerlens/internal/snapshot"
	"testing"
)

func TestRules(t *testing.T) {
	cases := []struct {
		name          string
		timer, target snapshot.Properties
		unit          string
		want, absent  []string
	}{
		{"healthy", nil, nil, "", nil, []string{"TL014", "TL004"}},
		{"disabled", snapshot.Properties{"UnitFileState": "disabled"}, nil, "", []string{"TL001"}, []string{"TL004"}},
		{"inactive", snapshot.Properties{"ActiveState": "inactive"}, nil, "", []string{"TL002"}, nil},
		{"missing target", nil, snapshot.Properties{"LoadState": "not-found"}, "", []string{"TL003"}, []string{"TL004"}},
		{"failed", nil, snapshot.Properties{"ActiveState": "failed", "Result": "exit-code"}, "", []string{"TL004"}, []string{"TL005"}},
		{"exec", nil, snapshot.Properties{"ActiveState": "failed", "Result": "exit-code", "ExecMainCode": "1", "ExecMainStatus": "203"}, "", []string{"TL004", "TL005"}, nil},
		{"stale exec", nil, snapshot.Properties{"Result": "exit-code", "ExecMainCode": "1", "ExecMainStatus": "203"}, "", nil, []string{"TL004", "TL005"}},
		{"signal not exec", nil, snapshot.Properties{"ActiveState": "failed", "Result": "exit-code", "ExecMainCode": "2", "ExecMainStatus": "203"}, "", []string{"TL004"}, []string{"TL005"}},
		{"active", nil, snapshot.Properties{"ActiveState": "active"}, "", []string{"TL006"}, []string{"TL007"}},
		{"remain", nil, snapshot.Properties{"ActiveState": "active", "RemainAfterExit": "yes"}, "", []string{"TL006", "TL007"}, nil},
		{"inactive remain", nil, snapshot.Properties{"RemainAfterExit": "yes"}, "", nil, []string{"TL007"}},
		{"nonservice", nil, snapshot.Properties{"ActiveState": "active", "RemainAfterExit": "yes"}, "x.target", []string{"TL006"}, []string{"TL007"}},
		{"condition", nil, snapshot.Properties{"ConditionResult": "no", "ConditionTimestamp": "Mon 2026-12-14 00:00:00 UTC"}, "", []string{"TL010"}, nil},
		{"unevaluated condition", nil, snapshot.Properties{"ConditionResult": "no", "ConditionTimestamp": "n/a"}, "", nil, []string{"TL010"}},
		{"timeout", nil, snapshot.Properties{"ActiveState": "failed", "Result": "timeout"}, "", []string{"TL004", "TL011"}, nil},
		{"stale timeout", nil, snapshot.Properties{"Result": "timeout"}, "", nil, []string{"TL011"}},
		{"reload timer", snapshot.Properties{"NeedDaemonReload": "yes"}, nil, "", []string{"TL012"}, nil},
		{"reload target", nil, snapshot.Properties{"NeedDaemonReload": "yes"}, "", []string{"TL012"}, nil},
		{"start limit", nil, snapshot.Properties{"ActiveState": "failed", "Result": "start-limit-hit"}, "", []string{"TL013"}, nil},
		{"missing target state", nil, snapshot.Properties{"LoadState": ""}, "", []string{"TL014"}, []string{"TL003"}},
		{"missing timer state", snapshot.Properties{"LoadState": ""}, nil, "", []string{"TL014"}, []string{"TL015"}},
		{"missing timer", snapshot.Properties{"LoadState": "not-found"}, nil, "", []string{"TL015"}, []string{"TL004"}},
		{"failed timer", snapshot.Properties{"ActiveState": "failed"}, nil, "", []string{"TL016"}, []string{"TL002"}},
		{"missing failed result", nil, snapshot.Properties{"ActiveState": "failed", "Result": ""}, "", []string{"TL004", "TL014"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tm := snapshot.Properties{"LoadState": "loaded", "ActiveState": "active", "UnitFileState": "enabled"}
			p := snapshot.Properties{"LoadState": "loaded", "ActiveState": "inactive", "Result": "success"}
			for k, v := range c.timer {
				tm[k] = v
			}
			for k, v := range c.target {
				p[k] = v
			}
			unit := c.unit
			if unit == "" {
				unit = "x.service"
			}
			r := Evaluate(snapshot.Snapshot{Timer: "x.timer", Target: unit, TimerProperties: tm, TargetProperties: p})
			got := map[string]bool{}
			for _, f := range r.Findings {
				got[f.Code] = true
				if f.Severity != "unknown" && len(f.Evidence) == 0 {
					t.Errorf("missing evidence: %v", f)
				}
			}
			for _, k := range c.want {
				if !got[k] {
					t.Errorf("missing %s: %v", k, r.Findings)
				}
			}
			for _, k := range c.absent {
				if got[k] {
					t.Errorf("unexpected %s", k)
				}
			}
			if c.name == "healthy" && len(r.Findings) != 0 {
				t.Errorf("unexpected findings %v", r.Findings)
			}
		})
	}
}
