# TimerLens

[**Avernell Labs**](https://github.com/avernell) · LAB-001 · [Release v0.1.0](https://github.com/avernell/timerlens/releases/tag/v0.1.0)


[![Validation](https://github.com/avernell/timerlens/actions/workflows/validation.yml/badge.svg?branch=main)](https://github.com/avernell/timerlens/actions/workflows/validation.yml)

**Explain systemd timers with evidence, not guesses.**

TimerLens is a local, read-only Linux CLI for investigating why a systemd timer or its target unit is not behaving as expected. It brings unit state, diagnostic findings, supporting properties and optional journal context into one report.

[Quick start](#quick-start) · [Diagnostic rules](#what-it-checks) · [Validation](#validation) · [Limitations](#privacy-and-limits)

> **Version 0.1.0.** Early-stage software, validated in CI on Ubuntu 22.04 and 24.04. See the validation matrix and known limitations below. [Releases](https://github.com/avernell/timerlens/releases).

## Example

A timer that targets an already-active oneshot service may not execute the service again. Here is an illustrative report from a synthetic fixture (not a real user's journal):

```console
$ timerlens explain demo.timer --user --no-journal
TimerLens / demo.timer (user)
Target: "demo.service"

[info] TL006: Target is active; a timer does not restart an already-active target.
  "demo.service": ActiveState="active"
  Next: Check whether the target is intended to remain active.
[warning] TL007: Active service has RemainAfterExit=yes; subsequent timer elapses may not start it again.
  "demo.service": ActiveState="active"
  "demo.service": RemainAfterExit="yes"
  Next: Review whether the service should return to inactive after completion.

Snapshot only. No system changes performed.
```

The findings explain the observed configuration, not whether that configuration is intentional. TimerLens complements `systemctl` and `journalctl`; it does not replace them. [See real CI findings and reproduction instructions](docs/demo.md).

## Quick start

Requires Linux with a working systemd manager and `systemctl`. Optional journal collection requires `journalctl`. Building from source requires Go 1.22 or later; use a maintained Go toolchain for distribution builds.

### Download a release (no Go installation needed)

[Download TimerLens v0.1.0](https://github.com/avernell/timerlens/releases/tag/v0.1.0).

Choose the archive matching your Linux machine (`uname -m`):

| Architecture | Archive |
| --- | --- |
| x86_64 | [Linux AMD64](https://github.com/avernell/timerlens/releases/download/v0.1.0/timerlens-v0.1.0-linux-amd64.tar.gz) |
| aarch64 | [Linux ARM64](https://github.com/avernell/timerlens/releases/download/v0.1.0/timerlens-v0.1.0-linux-arm64.tar.gz) |

Download [SHA256SUMS](https://github.com/avernell/timerlens/releases/download/v0.1.0/SHA256SUMS) to the same directory as your chosen archive. For example, from a directory containing the AMD64 archive and checksum file:

```sh
sha256sum --ignore-missing -c SHA256SUMS &&
tar -xzf timerlens-v0.1.0-linux-amd64.tar.gz &&
cd timerlens-v0.1.0-linux-amd64 &&
./timerlens --version
```

For ARM64, replace `amd64` with `arm64` in the archive and directory names. Do not extract or run the binary if verification fails. Checksums verify integrity against the published checksum file; they are not a separate signature. ARM64 is cross-compiled and has not been execution-tested.

### Build from source

```sh
git clone https://github.com/avernell/timerlens.git
cd timerlens
go build -trimpath -o timerlens ./cmd/timerlens
./timerlens --version
```

### Inspect a timer

```sh
systemctl --user list-timers --all
./timerlens explain YOUR.timer --user
```

Replace `YOUR.timer` with an actual unit name. For system-wide timers, use `systemctl list-timers --all` and omit `--user` from the TimerLens command. No installation or privilege escalation is required; journal visibility depends on your permissions.

| Command | Purpose |
| --- | --- |
| `timerlens explain YOUR.timer --user` | Inspect a user timer |
| `timerlens explain YOUR.timer` | Inspect a system timer |
| `timerlens explain YOUR.timer --json` | Machine-readable report |
| `timerlens explain YOUR.timer --no-journal` | Skip journal collection |
| `timerlens rules` | List implemented diagnostic rules |

Use `./timerlens` instead of `timerlens` if the binary is not on your PATH.

## What it checks

| Codes | Observations |
| --- | --- |
| TL001–TL002 | Disabled unit file or inactive timer |
| TL003–TL005 | Missing or failed target; execution-stage failure indication |
| TL006–TL007 | Active target and RemainAfterExit |
| TL010–TL013 | Recorded condition failure, timeout, reload needed, start limit |
| TL014–TL016 | Insufficient evidence, unloaded/missing timer, failed timer |

Fourteen rules are implemented; TL008 and TL009 are deferred. Findings may coexist and do not establish that a timer caused a target failure.

## Validation

| Environment | Scope | Result |
| --- | --- | --- |
| Ubuntu 22.04 / 24.04 | User manager | 13/13 fixtures on each environment; repeated diagnostic checks passed |
| Ubuntu 22.04 / 24.04 | System manager | Read-only smoke checks passed |
| Arch Linux / systemd 262.2 | User manager | 13/13 fixtures, 130/130 measured invocations (earlier dev.5) |
| Linux AMD64 / ARM64 | Packaging | Build and checksum checks passed; native execution checked on AMD64 only |

Version 0.1.0 CI: [commit d96a217](https://github.com/avernell/timerlens/actions/runs/49463132231).

### Performance

Historical development-preview measurements (v0.1.0-dev.7, commit `12506b9`, [CI run](https://github.com/avernell/timerlens/actions/runs/49462372082)):

| CI environment | Full median | No-journal median | Maximum full RSS |
| --- | ---: | ---: | ---: |
| Ubuntu 22.04 / systemd 249 | 31.893 ms | 15.798 ms | 7.25 MiB |
| Ubuntu 24.04 / systemd 255 | 16.497 ms | 15.567 ms | 9.33 MiB |

26 warm-cache invocations per mode per environment, with alternating mode order. RSS is GNU time's reported maximum, not simultaneous process-tree memory. These are maintainer-controlled measurements, not independent benchmarks, competitor comparisons or guarantees for the current binary. The earlier Arch Linux run measured medians of 30.449 ms (full) and 21.099 ms (no journal); its RSS measurements are invalid. See [historical methodology and results](docs/benchmark.md).

## Privacy and limits

- No telemetry, network requests, daemon, automatic repairs or privilege escalation. No external Go module dependencies.
- Optional journal samples are bounded and matched to unit and invocation metadata. Manager records provide context, not causal evidence. Message text is excluded unless `--journal-messages` is explicitly requested.
- Observations are sequential, not atomic. Historical invocations may be unavailable. No findings or no visible journal entries does not prove successful execution.
- TL013 requires an observed `Result=start-limit-hit`. Some systemd versions retain an earlier failure result after rate limiting; absence of TL013 does not exclude rate limiting. See [systemd issue #32203](https://github.com/systemd/systemd/issues/32203).
- ARM64 is cross-compiled but not execution-tested; TL014 and TL016 have synthetic test coverage rather than live fixtures. Version 0.1.0 has not been retested on Arch Linux.
- Reports contain local metadata. Review before sharing; see [SECURITY.md](SECURITY.md).

Exit codes: `0` report generated (even if findings include errors); `2` invalid arguments; `3` collection/output failure. Partial target collection is reported in the output.

## Development

```sh
go test ./...
go vet ./...
python3 -m unittest discover -s tests/integration -v
```

| Resource | Details |
| --- | --- |
| [Architecture](docs/architecture.md) | Collector, diagnosis and reporting design |
| [Development validation](docs/development-validation.md) | Live fixtures and their effects on the user manager |
| [Benchmarks](docs/benchmark.md) | Historical methodology and aggregate results |
| [Changelog](CHANGELOG.md) | Version history |
| [Contributing](CONTRIBUTING.md) | Bug reports and contributions |
| [Security](SECURITY.md) | Responsible reporting and privacy |

Build candidate archives locally with `bash scripts/package.sh` (Linux, Go, GNU tar/gzip/sha256sum). This does not publish anything.

Small, redacted reproductions of real timer issues are especially welcome.

## License

License text: [Apache-2.0](LICENSE).
