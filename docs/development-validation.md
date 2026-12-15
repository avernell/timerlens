# Development validation

TimerLens v0.1.0 is publicly released. This document describes the live integration protocol and retains historical LAB measurements where labeled. See [the final CI run](https://github.com/avernell/timerlens/actions/runs/49464832028) and [worked examples](demo.md).

TimerLens is a read-only diagnostic CLI for systemd timers and their target units. It reports observations with evidence and does not claim to establish a historical cause without evidence. It performs no remediation, sends no telemetry, and requires no network access.

## Build and test

Requires Go 1.22 or newer. For live diagnostics, Linux with a working systemd manager and systemctl is required.

```sh
go test ./...
go vet ./...
go build -o timerlens ./cmd/timerlens
./timerlens --version
./timerlens explain example.timer --user
./timerlens explain example.timer --json
./timerlens rules
# Include potentially private journal messages explicitly:
./timerlens explain example.timer --user --journal-messages
# Disable journal collection:
./timerlens explain example.timer --no-journal
```

Use an actual timer name on your system. The default scope is the system manager. `--user` selects the current user's manager. Exit status: 0 = report generated (not necessarily healthy), 2 = invalid arguments, 3 = collection/output failure. Partial target collection is explicitly reported in the report.

## Limitations

TimerLens provides an optional bounded journal sample matched to the observed target invocation. By default only metadata is collected, not MESSAGE. The query is limited to the current boot, 40 entries and 1 MiB of subprocess output per source, and the shared five-second collection deadline. Target state is rechecked after the query; changed state causes the sample to be discarded. Only trusted process metadata (_SYSTEMD_INVOCATION_ID and unit fields) establishes association. A separate manager_journal sample filters unit and invocation together with journal-assigned sender metadata. Manager fields UNIT/INVOCATION_ID and user equivalents are not intrinsically trusted; this is context only, never causal evidence. The user-manager query can read matching visible system-journal records; permission and storage vary. Inactive units may have no invocation ID; no matching visible records does not prove no execution. Journal permissions and retention may restrict visibility. Journal text is descriptive, not proof of a root cause. TL008 and TL009 are deferred; TL015 and TL016 were added to distinguish missing/unloaded and failed timers. A current failed target is not proof that the timer caused its failure. Sequential snapshots are not atomic. Unit names are deliberately restricted to literal names; some unusual valid names may be unsupported. No findings does not establish success. LAB-007 passed 9/9 user-manager cases on Arch Linux/systemd 262.2. LAB-009 passed 13/13 user-manager cases and 130/130 measured repetitions on Arch Linux/systemd 262.2. Version 0.1.0 passed live CI on Ubuntu 22.04 and 24.04; the earlier Arch Linux results do not establish current-version compatibility. JSON includes local unit names, properties, invocation and boot IDs, and timestamps; review before sharing. --journal-messages can expose secrets and other private content, including in JSON. Error reports currently do not include systemctl stderr. LAB-007 single-run wall times ranged from 20.53 to 106 ms (not a repeatable benchmark).

Architecture: CLI -> collector -> snapshot -> deterministic diagnose engine -> text/JSON report. The collector accepts a runner interface for offline tests. The project uses the Go standard library only.

License: Apache-2.0.

## Live integration campaign

On a Linux desktop with a working systemd user manager, Python 3, GNU time (/usr/bin/time) and Go:

```sh
go build -o timerlens ./cmd/timerlens
python3 tests/integration/live.py
python3 tests/integration/live.py --apply --out live-results.json
```

The first Python command only displays the test matrix. The second creates uniquely named, disposable units under `$XDG_RUNTIME_DIR/systemd/user`, reloads the **user** manager, starts only the test units, and stops/removes them at exit. No sudo, no enabling units, no editing existing files. Reloading the user manager also picks up any unrelated pending unit-file changes; do not run during other unit configuration work. Fixture failures are intentional. Interrupt with Ctrl-C for cleanup; a forced kill or system crash may leave runtime fixture files until logout/reboot. The report contains test-unit metadata, not raw journal messages. Review before sharing. The release CI passed this live campaign on Ubuntu 22.04 and 24.04. The reload fixture edits only its own disposable timer. The campaign includes 13 cases. Historical/insufficient-evidence and failed timer states are still not exercised in live tests.

### Repeatable performance measurements

The harness defaults to five measured repetitions per fixture per mode (130 invocations across 13 fixtures, plus 13 baseline diagnostics). Use `--repeats 1` to smoke-test or `--repeats 10` for more observations. Modes alternate order. Every sample must match the baseline diagnostic codes and the stricter expected-code matrix. No cache flushing, no claim of cold-start performance. Run without competing workloads if practical. The JSON records raw metrics, per-case and pooled min/median/max, failed sample counts, binary SHA-256, kernel, and architecture. Pooled medians mix different workloads; use per-case medians for comparisons.

LAB-010 uses GNU `time` (`/usr/bin/time`) to avoid contamination from the Python parent's pre-exec memory. Its `%M` result is the kernel-reported peak RSS, not simultaneous aggregate process-tree RSS or Go heap usage. Wall time includes the launcher and Python wait overhead; CPU time is rounded to centiseconds. The LAB-009 RSS results (all 27956 KiB) are invalid for evaluating TimerLens memory. Its wall measurements remain historical results for that protocol; do not compare small changes between protocols as regressions or improvements.

## Compatibility validation

The included GitHub Actions workflow targets Ubuntu 22.04 and 24.04 on hosted VMs. It runs unit tests, native user-manager fixtures and a read-only system-manager smoke test. The final release CI completed successfully on both Ubuntu versions. Its temporary CI-only `loginctl enable-linger` step is not part of the desktop test procedure. Arch Linux/systemd 262.2 was live-tested with an earlier development version. ARM64 has been cross-compiled, not executed. TL014 and TL016 have no live fixture yet. No adoption or independent competitive benchmark is claimed.

## Packaging

`scripts/package.sh` creates tarballs and SHA256SUMS locally. The release packaging job verifies both archives and executes the AMD64 version command. It builds separately from the live integration jobs; their binaries need not be byte-identical.
