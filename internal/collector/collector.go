// Package collector reads systemd state without changing any unit.
package collector

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/avernell/timerlens/internal/snapshot"
)

// Restrict inputs to literal unit names, never patterns or options.
var unitName = regexp.MustCompile(`^[A-Za-z0-9_:.@\\-]+\.[A-Za-z]+$`)

func ValidUnit(s string) bool {
	return len(s) <= 255 && !strings.HasPrefix(s, "-") && unitName.MatchString(s)
}

type Runner interface {
	Run(context.Context, ...string) ([]byte, error)
}
type Systemctl struct{}

func (Systemctl) Run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "systemctl", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "SYSTEMD_COLORS=0", "SYSTEMD_PAGER=cat")
	return cmd.Output()
}

var timerKeys = []string{"Id", "LoadState", "ActiveState", "SubState", "UnitFileState", "Unit", "LastTriggerUSec", "NextElapseUSecRealtime", "NextElapseUSecMonotonic", "Persistent", "NeedDaemonReload", "Result"}
var targetKeys = []string{"Id", "LoadState", "ActiveState", "SubState", "Result", "ExecMainCode", "ExecMainStatus", "ExecMainStartTimestamp", "ExecMainExitTimestamp", "RemainAfterExit", "NeedDaemonReload", "ConditionResult", "ConditionTimestamp", "InvocationID", "Type"}

func parse(data []byte) snapshot.Properties {
	p := snapshot.Properties{}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok && k != "" {
			p[k] = v
		}
	}
	return p
}
func read(ctx context.Context, r Runner, user bool, unit string, keys []string) (snapshot.Properties, error) {
	args := []string{"--no-pager", "--no-ask-password"}
	if user {
		args = append(args, "--user")
	} else {
		args = append(args, "--system")
	}
	args = append(args, "show", "--all", "--property="+strings.Join(keys, ","), "--", unit)
	data, err := r.Run(ctx, args...)
	p := parse(data)
	if err != nil {
		// systemctl may return nonzero for a missing unit but still report LoadState.
		var exit *exec.ExitError
		if errors.As(err, &exit) && p.Is("LoadState", "not-found") {
			return p, nil
		}
		return nil, fmt.Errorf("systemctl show %s: %w", unit, err)
	}
	if p["LoadState"] == "" || p["Id"] == "" {
		return nil, fmt.Errorf("systemctl returned incomplete properties for %s", unit)
	}
	return p, nil
}
func Collect(ctx context.Context, r Runner, user bool, timer string) (snapshot.Snapshot, error) {
	s := snapshot.Snapshot{CollectedAt: time.Now().UTC(), Scope: "system", Timer: timer}
	if user {
		s.Scope = "user"
	}
	if !ValidUnit(timer) || !strings.HasSuffix(timer, ".timer") {
		return s, fmt.Errorf("expected a literal .timer unit name")
	}
	p, err := read(ctx, r, user, timer, timerKeys)
	if err != nil {
		return s, err
	}
	s.TimerProperties = p
	if p.Is("LoadState", "not-found") {
		return s, nil
	}
	s.Target = p["Unit"]
	if !ValidUnit(s.Target) {
		s.Warnings = append(s.Warnings, "Target unit missing or unsupported; target not inspected.")
		return s, nil
	}
	p, err = read(ctx, r, user, s.Target, targetKeys)
	if err != nil {
		s.Warnings = append(s.Warnings, err.Error())
		return s, nil
	}
	s.TargetProperties = p
	return s, nil
}
