# Security policy

TimerLens is a local, read-only CLI. Development snapshots are not supported releases. No production support or security response SLA is promised.

For a potential vulnerability, please use GitHub's private vulnerability reporting for this repository **if enabled**. Do not open a public issue containing exploit details, secrets or raw journals. If private reporting is not available, open a minimal issue requesting a private contact channel without disclosing sensitive details.

Include the version, Linux distribution, systemd version, a minimal reproduction and expected/actual behavior. Remove local unit names, user identifiers, boot and invocation IDs, paths and timestamps if sensitive. Do not share `--journal-messages` output without reviewing it. Never send credentials.

TimerLens invokes local `systemctl` and `journalctl` from PATH. Use a trusted environment, avoid unnecessary root privileges, and review advice before manually changing any service. It does not perform repairs or send telemetry.
