# Contributing

Bug reports and small, focused improvements are welcome.

- Describe the actual problem and include the TimerLens and systemd versions.
- Prefer synthetic units or minimal redacted reproductions over host-specific logs.
- New diagnostic rules must document supporting evidence, counterexamples and uncertainty.
- Add positive, negative and missing-data tests; do not introduce runtime dependencies without discussion.
- Run `go test ./...`, `go vet ./...` and `python3 -m unittest discover -s tests/integration -v` before submitting.
- Read the integration safety notes in `docs/development-validation.md` before running fixtures with `--apply`.

Do not assume that a failed target was triggered by a timer, or that an empty journal means nothing happened. Avoid unsolicited mass changes. Contributions are under Apache-2.0.

## Reporting an issue

Use the [issue chooser](https://github.com/avernell/timerlens/issues/new/choose) for bugs or feature requests. Include the smallest reproducible example you can share. If a diagnostic seems wrong, include the relevant redacted observed properties and diagnostic codes rather than a full journal. Follow [SECURITY.md](SECURITY.md) for potential vulnerabilities.

No account or telemetry is required to run TimerLens. Feedback is voluntary. Public issues are not a private support channel.
