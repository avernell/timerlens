# TimerLens

**Explain what a systemd timer is doing — and what the evidence actually says.**

TimerLens is a local, read-only Linux CLI for investigating systemd timers and their target units. Instead of switching between several commands, inspect a single report with diagnostic codes, observations, evidence and suggested next checks.

> Version 0.1.0 release candidate. Not yet publicly released. The preceding development preview passed Ubuntu 22.04 and 24.04 CI; Arch Linux testing covers an earlier version. Final candidate CI is pending.

## Quick start

Requires Linux, a working systemd manager, `systemctl`, and Go 1.22 or newer to build. `journalctl` is used for optional journal collection. Use a maintained Go toolchain for distribution builds.

```sh
go build -trimpath -o timerlens ./cmd/timerlens
./timerlens --version
systemctl --user list-timers --all
./timerlens explain YOUR.timer --user
```

Replace `YOUR.timer` with a real unit name. Omit `--user` for the system manager. No installation or elevated privileges are required to build; journal visibility depends on your permissions.

```sh
./timerlens explain YOUR.timer --user --json
./timerlens explain YOUR.timer --user --no-journal
./timerlens rules
```

## Example

Illustrative synthetic fixture: a timer targets a oneshot service that stays active after completion (`RemainAfterExit=yes`). TimerLens reports TL006 and TL007 and shows the supporting properties. This can explain why later timer elapses may not start the service again. The tool does not claim that the configuration is always wrong.

```text
[info] TL006: Target is active; a timer does not restart an already-active target.
[warning] TL007: Active service has RemainAfterExit=yes; subsequent timer elapses may not start it again.
```

## What it checks

| Codes | Observations |
| --- | --- |
| TL001–TL002 | Disabled unit file or inactive timer |
| TL003–TL005 | Missing or failed target; execution-stage failure indication |
| TL006–TL007 | Active target and RemainAfterExit |
| TL010–TL013 | Recorded condition failure, timeout, reload needed, start limit |
| TL014–TL016 | Insufficient evidence, unloaded/missing timer, failed timer |

TL008 and TL009 are deferred. The current engine implements 14 rules. Findings can coexist and do not imply that the timer caused a target failure.

## Privacy and limits

- No network requests, telemetry, daemon, automatic repairs or privilege escalation.
- Optional bounded journal samples match unit and invocation metadata. Manager events are context, not causal evidence. No message text is collected by default; `--journal-messages` explicitly enables it.
- Snapshots are sequential, not atomic; historical invocations may be unavailable. An empty report does not prove success, and empty journals do not prove that a task never ran.
- TL013 requires an observed `Result=start-limit-hit`. Some systemd versions retain an earlier failure result after rate limiting; absence of TL013 does not exclude rate limiting. See [systemd issue #32203](https://github.com/systemd/systemd/issues/32203).
- Reports include local metadata. Review before sharing, especially if message text was enabled. See [SECURITY.md](SECURITY.md).
- Exit codes: 0 report generated (findings may include errors); 2 invalid arguments; 3 collection/output failure. Partial target collection is reported in the output.

## Validation

Historical LAB-009 (v0.1.0-dev.5) on Arch Linux/systemd 262.2: 13/13 user-manager fixtures, 130/130 measured invocations conforming to expected codes. Median 30.449 ms with journals, 21.099 ms without journals. Maintainer-run, warm-cache, not a competitor benchmark or independent accuracy estimate. RSS measurements from that run are invalid. [Methodology and aggregate results](docs/benchmark.md).

Development preview v0.1.0-dev.7: [GitHub Actions run 49462372082](https://github.com/avernell/timerlens/actions/runs/49462372082), source commit `12506b9`. Both Ubuntu environments passed 13/13 user-manager fixture baselines, 52/52 repeated invocations each, and read-only system-manager smoke checks. No cleanup errors were reported. AMD64 and ARM64 candidate packages passed build and checksum verification.

| CI environment | Full median (ms) | No-journal median (ms) | Maximum full RSS (MiB) |
| --- | ---: | ---: | ---: |
| Ubuntu 22.04 / systemd 249 | 31.893 | 15.798 | 7.25 |
| Ubuntu 24.04 / systemd 255 | 16.497 | 15.567 | 9.33 |

26 measured invocations per mode per environment. Warm-cache, alternating mode order, GNU time peak RSS (not simultaneous process-tree memory). These are maintainer-controlled CI measurements, not independent benchmarks or guaranteed performance. ARM64 is cross-compiled but not execution-tested. The current preview has not been revalidated on Arch Linux; TL014 and TL016 are covered by synthetic tests rather than live fixtures.

```sh
go test ./...
go vet ./...
python3 -m unittest discover -s tests/integration -v
```

See [development validation](docs/development-validation.md) for the live fixture procedure and its effects on the user manager. Local candidate archives: `bash scripts/package.sh` (Linux, Go, GNU tar/gzip/sha256sum). This does not publish anything.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Bug reports with small redacted reproductions are particularly helpful.

License: Apache-2.0 (proposed for public release, included in this development snapshot).
