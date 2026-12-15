# LAB-005 architecture decision record

- Go, standard library only; systemctl show via direct argument vector, never a shell.
- Read only an explicit allowlist of timer and target properties. Resolve target using the timer's Unit property, not filename conventions.
- Distinguish missing values from negative observations. Report collection errors separately from unit failures.
- Stable diagnostic codes and evidence triples (unit, property, value). Reports use JSON schema version 1; development schema may change before release.
- Keep rules pure and independent of systemd calls.
- A 5-second collection deadline covers both systemctl calls. No automatic privilege escalation or system modification.
- Current state and historical attribution are separate: no claim that the last timer trigger caused a service error.
- Next: integration fixtures and error reporting, journal collection bounded by invocation IDs, then real system/user manager validation and compatibility tests.
