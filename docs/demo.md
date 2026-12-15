# A real systemd diagnostic example

TimerLens v0.1.0, Ubuntu 24.04, systemd 255.4-1ubuntu8.19. [Final validation run 49464832028](https://github.com/avernell/timerlens/actions/runs/49464832028), release source commit `2f61683`.

These are excerpts from actual JSON findings produced by TimerLens against disposable systemd user units, not simulated command output or customer data. Fixture names below are shortened for readability; finding messages, evidence values and advice are preserved. Journal metadata and timestamps are omitted.

## Case 1: a successful service stays active

Independent systemctl observations: `ActiveState=active`, `SubState=exited`, `Result=success`, `ExecMainStatus=0`. The controlled fixture uses a oneshot service with `RemainAfterExit=yes`.

```text
[info] TL006: Target is active; a timer does not restart an already-active target.
  ActiveState=active
  Next: Check whether the target is intended to remain active.
[warning] TL007: Active service has RemainAfterExit=yes; subsequent timer elapses may not start it again.
  ActiveState=active
  RemainAfterExit=yes
  Next: Review whether the service should return to inactive after completion.
```

A successful exit does not imply the service returned to inactive. This is not necessarily a configuration error; the intended lifecycle matters.

## Case 2: a failed service

Independent systemctl observations: `ActiveState=failed`, `Result=exit-code`, `ExecMainStatus=1`. The fixture intentionally runs a failing command.

```text
[error] TL004: Target is currently failed; the triggering source is not established.
  ActiveState=failed
  Next: Inspect target journal for the failed invocation.
```

The fixture harness knows how it started the service. TimerLens itself deliberately does not claim the timer caused the failure merely because the service is failed.

## Reproduce the campaign

Use a non-root Linux account with a working systemd user manager, Go 1.22 or newer, Python 3 and GNU time. Prefer a disposable VM. Read [the live validation safety notes](development-validation.md#live-integration-campaign) first.

```sh
git clone --branch v0.1.0 https://github.com/avernell/timerlens.git
cd timerlens
go build -o timerlens ./cmd/timerlens
python3 tests/integration/live.py
python3 tests/integration/live.py --apply --binary ./timerlens --repeats 2 --out demo-results.json
```

The first Python command is a dry run. The second creates and removes disposable user units and reloads the user manager. Do not run it while changing other user unit files. No sudo or permanent unit installation is required. Review JSON before sharing.

To view only the two findings (requires jq):

```sh
jq '.cases[] | select(.case == "remain" or .case == "exit") | {case,status,findings:.report.findings}' demo-results.json
```

## Observed validation results

The Ubuntu 24.04 run passed 13/13 fixture baselines and 52/52 measured invocations, with zero cleanup errors. Warm-cache pooled wall-time medians: 32.989 ms with journal collection and 16.002 ms without, 26 invocations per mode. These are maintainer-run measurements, not independent benchmarks or guaranteed performance.

The live test binary and packaged binary were built in separate CI jobs from the same source commit, and their SHA-256 hashes differ. These fixture results are for the live-test build, not a byte-identical test of the downloadable executable. The packaging job separately verified the archives and executed the AMD64 binary's version command. ARM64 was cross-compiled but not execution-tested.

See the [release](https://github.com/avernell/timerlens/releases/tag/v0.1.0) and [validation run](https://github.com/avernell/timerlens/actions/runs/49464832028). CI artifacts may expire; the commands above reproduce the campaign independently.
