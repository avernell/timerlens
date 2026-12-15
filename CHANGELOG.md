# Changelog

## 0.1.0 (release candidate; not yet published)

Initial early-stage release.

- Read-only inspection of systemd timers and their target units, in user and system scopes.
- Fourteen evidence-based diagnostic rules with human-readable and JSON output.
- Optional bounded process and manager journal samples; message text is opt-in.
- No automatic remediation, network requests, telemetry or external Go module dependencies.
- Linux AMD64 and ARM64 candidate archives with SHA-256 checksums.
- The development preview passed Ubuntu 22.04 and 24.04 user-manager integration fixtures and read-only system-manager smoke checks.

Known limitations: sequential snapshots are not atomic; historical events and journal permissions may limit evidence; the absence of TL013 does not rule out rate limiting on all systemd versions. ARM64 has not been execution-tested. TL014 and TL016 have synthetic rather than live-fixture coverage. The latest candidate has not yet been retested on Arch Linux. See the README for exact validation provenance.

This candidate is awaiting final CI and maintainer approval before public release.
