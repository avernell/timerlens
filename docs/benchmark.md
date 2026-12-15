# Historical validation: LAB-009

Development version 0.1.0-dev.5; Arch Linux, systemd 262.2, x86_64, two logical CPUs. Maintainer-run tests, not independent results. Warm repeated invocations, alternating mode order. 13 fixture baselines and 130 measured invocations passed; no cleanup errors reported. No raw local IDs or journal entries are included.

| Mode | Passed | Minimum (ms) | Median (ms) | Maximum (ms) |
|---|---:|---:|---:|---:|
| full | 65/65 | 8.033 | 30.449 | 158.069 |
| no-journal | 65/65 | 9.006 | 21.099 | 64.707 |

| Fixture | Baseline | Full median (ms) | No-journal median (ms) |
|---|---|---:|---:|
| waiting | pass | 17.210 | 17.914 |
| inactive | pass | 21.711 | 21.339 |
| exit | pass | 51.803 | 20.767 |
| exec | pass | 48.685 | 21.482 |
| remain | pass | 111.082 | 38.589 |
| timeout | pass | 50.434 | 25.656 |
| condition | pass | 21.220 | 21.099 |
| missing-target | pass | 23.945 | 25.672 |
| missing-timer | pass | 9.836 | 9.562 |
| disabled | pass | 24.546 | 26.108 |
| start-limit | pass | 84.892 | 31.159 |
| completed | pass | 49.051 | 18.864 |
| reload | pass | 17.188 | 16.975 |

RSS values from this run are invalid for assessing TimerLens memory: the launcher may contaminate peak RSS. A corrected GNU time measurement is prepared but not yet live-tested. No cold-start, competitor, user productivity or cross-distribution performance claim is made. These figures are historical and do not certify newer binaries.
