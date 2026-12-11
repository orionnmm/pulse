# Pulse – Milestone 1: Local Monitoring

**Version:** v0.1  
**Project:** Pulse – Go-powered Infrastructure & Runtime Observability  
**Milestone:** Build a local monitoring agent and terminal dashboard  
**Primary Language:** Go

---

## 1. Milestone Objective

Build the first working version of Pulse, a lightweight server monitoring application written in Go.

The application consists of two independent components:

1. **Pulse Agent:** Collects operating system and hardware resource metrics.
2. **Pulse TUI:** Displays collected metrics through an interactive terminal dashboard.

Initially, both components will run on the same machine. Remote monitoring and gRPC communication will be introduced in a later milestone.

### Main Goal

Create a functional terminal dashboard that continuously monitors the local machine's resource utilization.

---

## 2. Architecture

### Initial Architecture

```text
┌───────────────────────────────────────┐
│              Pulse TUI                │
│                                       │
│  - CPU Usage                          │
│  - Memory Usage                       │
│  - Disk Usage                         │
│  - Network Throughput                 │
│  - Load Average                       │
│  - Historical Sparklines              │
│                                       │
└───────────────────┬───────────────────┘
                    │
                    │ MetricsProvider
                    │ Interface
                    ▼
┌───────────────────────────────────────┐
│             Pulse Agent               │
│                                       │
│  ┌─────────────────────────────────┐  │
│  │         Host Collector          │  │
│  ├─────────────────────────────────┤  │
│  │ CPU Collector                   │  │
│  │ Memory Collector                │  │
│  │ Disk Collector                  │  │
│  │ Network Collector               │  │
│  │ Load Average Collector          │  │
│  └─────────────────────────────────┘  │
│                                       │
│          Metric Data Model            │
└───────────────────────────────────────┘
```

### Architectural Requirements

- Keep the Agent and TUI responsibilities separate.
- Use interfaces to decouple metric collection from presentation.
- Use a common metric data model.
- Avoid coupling the TUI directly to gopsutil.
- Keep the architecture ready for future gRPC communication.

---

## 3. Technology Stack

| Component | Technology | Purpose |
|---|---|---|
| Language | Go | Main implementation |
| OS Metrics | gopsutil | System resource collection |
| TUI Framework | Bubble Tea | Terminal application |
| Terminal Styling | Lip Gloss | Styling and layout |
| UI Components | Bubbles | Tables, viewports and inputs |
| Logging | slog | Structured logging |
| Configuration | YAML | Agent configuration |
| Testing | Go testing | Unit and integration tests |

### Main Dependencies

```bash
go get github.com/shirou/gopsutil/v4
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/lipgloss
go get github.com/charmbracelet/bubbles
```

---

## 4. Metrics to Collect

### 4.1 CPU Metrics

- Overall CPU utilization (%).
- CPU utilization per core.
- Number of logical CPU cores.
- CPU usage history.

### 4.2 Memory Metrics

- Total memory.
- Used memory.
- Available memory.
- Memory utilization (%).
- Swap total.
- Swap used.

### 4.3 Disk Metrics

- Total disk space.
- Used disk space.
- Available disk space.
- Disk utilization (%).
- Disk read bytes.
- Disk write bytes.
- Disk read/write throughput.

### 4.4 Network Metrics

- Network interfaces.
- Received bytes.
- Transmitted bytes.
- Receive throughput (bytes/sec).
- Transmit throughput (bytes/sec).
- Received packets.
- Transmitted packets.

### 4.5 Load Average

- 1-minute load average.
- 5-minute load average.
- 15-minute load average.

**Note:** Load average is platform-dependent. Handle unsupported platforms gracefully.

---

## 5. Metric Data Model

Create a common data model that the Agent uses to provide information to the TUI.

Example:

```go
type HostMetrics struct {
    Timestamp time.Time

    CPU     CPUMetrics
    Memory  MemoryMetrics
    Disk    DiskMetrics
    Network NetworkMetrics
    Load    LoadMetrics
}
```

Example CPU model:

```go
type CPUMetrics struct {
    UsagePercent float64
    CoreCount    int
    PerCore      []float64
}
```

Example memory model:

```go
type MemoryMetrics struct {
    TotalBytes     uint64
    UsedBytes      uint64
    AvailableBytes uint64
    UsagePercent   float64
}
```

Example network model:

```go
type NetworkMetrics struct {
    ReceiveBytesPerSecond float64
    TransmitBytesPerSecond float64
}
```

The exact model can evolve as the project grows.

Requirements:

- Use consistent units.
- Include timestamps.
- Handle collection errors.
- Avoid exposing gopsutil-specific structures to the TUI.

---

## 6. Agent Responsibilities

The Pulse Agent is responsible for collecting and normalizing host metrics.

### Requirements

1. Implement independent collectors.
2. Collect metrics periodically.
3. Normalize collected data.
4. Handle unsupported metrics.
5. Handle collection errors without crashing the application.
6. Provide a unified metrics interface.
7. Support configurable collection intervals.

### Suggested Interface

```go
type MetricsProvider interface {
    Collect(ctx context.Context) (*HostMetrics, error)
}
```

### Collection Interval

Default interval: 1 second.

Make the interval configurable through YAML.

Example:

```yaml
agent:
  collection_interval: 1s
```

---

## 7. TUI Responsibilities

The Pulse TUI provides a real-time view of collected system metrics.

### Main Dashboard Layout

```text
┌──────────────────────────────────────────────────────────────┐
│ PULSE                                    CONNECTED    10:30   │
│ Host: local-machine | OS: Linux | Architecture: amd64         │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  CPU                 MEMORY              DISK                │
│  32.5%               68.2%               42.1%               │
│  8 Cores             10.9 / 16 GB        210 / 500 GB         │
│                                                              │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  CPU HISTORY                                                 │
│  ▁▂▃▅▄▃▂▄▆▅▃▂▄▅▆▃▂▄▅                                         │
│                                                              │
│  MEMORY HISTORY                                              │
│  ▃▃▄▃▄▅▄▅▅▆▅▆▆▅▆▆▇▆▇                                         │
│                                                              │
├──────────────────────────────────────────────────────────────┤
│ NETWORK                                                      │
│                                                              │
│  RX: 12.4 MB/s                  TX: 4.8 MB/s                 │
│                                                              │
├──────────────────────────────────────────────────────────────┤
│ LOAD AVERAGE                                                 │
│  1m: 1.24          5m: 1.18          15m: 0.98               │
├──────────────────────────────────────────────────────────────┤
│ [q] Quit                     [r] Refresh                     │
└──────────────────────────────────────────────────────────────┘
```

Values are illustrative.

### TUI Requirements

- Display current CPU usage.
- Display memory utilization.
- Display disk utilization.
- Display network throughput.
- Display load average.
- Display historical sparklines.
- Refresh metrics automatically.
- Support terminal resizing.
- Provide keyboard navigation.
- Handle collection errors gracefully.

### Keyboard Shortcuts

| Key | Action |
|---|---|
| q | Quit |
| r | Refresh |
| ? | Show help |
| Ctrl+C | Exit application |

---

## 8. Suggested Project Structure

```text
pulse/
│
├── cmd/
│   ├── pulse/
│   │   └── main.go
│   │
│   └── pulse-agent/
│       └── main.go
│
├── internal/
│   ├── agent
