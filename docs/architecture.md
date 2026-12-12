# Local Mode and Remote mode

| Responsibility | Local mode | Remote mode |
| :--- | :--- | :--- |
| Metric model | Same | Same |
| Metric units | Same | Same |
| Agent collectors | Same | Same |
| Agent calculations | Same | Same |
| Provider | LocalProvider | GRPCProvider |
| Transport | In-process | gRPC |
| TUI formatting | Same | Same |


# Note

## CPU Metrics
This document describes the CPU metrics collected by the system, their data sources, and their meanings

| Field | Source | Meaning |
|---|---|---|
| UsagePercent | CPU time counters | Overall CPU busy percentage |
| CoreUsage | Per-CPU time counters | Usage percentage for each logical CPU |
| UserPercent | User + Nice deltas | CPU time spent running applications |
| SystemPercent | System + Irq + Softirq deltas | CPU time spent in the kernel |
| IOWaitPercent | Iowait delta | CPU time waiting for I/O |
| StealPercent | Steal delta | CPU time taken by the hypervisor |
| Load1 | Load average API | 1-minute load average |
| Load5 | Load average API | 5-minute load average |
| Load15 | Load average API | 15-minute load average |
| LogicalCores | CPU count API | Number of logical CPUs |
| PhysicalCores | CPU count API | Number of physical cores |
| FrequencyMHz | CPU information API | Average reported CPU frequency |
