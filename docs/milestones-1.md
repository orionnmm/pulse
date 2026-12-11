# Milestone 1 – Local System Monitoring (Pulse v0.1)

## 1. Objective

Build the first working version of Pulse: a Go-based system monitoring agent and an interactive terminal dashboard.

The agent collects local machine resource metrics, while the TUI displays those metrics in a readable, continuously updating dashboard.

The initial version focuses on monitoring the machine where Pulse is running. Remote monitoring will be introduced in Milestone 2.

## 2. Scope

### Host Metrics

| Category | Metrics |
|---|---|
| CPU | Overall usage, per-core usage |
| Memory | Total, used, available, usage percentage |
| Disk | Total space, used space, available space, usage percentage |
| Network | Bytes received/sent, download/upload throughput |
| System | Hostname, operating system, uptime, load average |

### TUI Dashboard

- Display current system resource utilization.
- Show CPU and memory usage with visual indicators.
- Display network throughput.
- Show disk and system information.
- Refresh metrics periodically.
- Support keyboard-based navigation.
- Handle collection errors without crashing.

## 3. Architecture

Pulse v0.1 consists of two main responsibilities:

**Agent:** Collects and prepares system metrics.

**TUI:** Requests metrics from the agent and presents them in the terminal.

```text
             User
              |
              v
      +---------------+
      |   Pulse TUI   |
      |---------------|
      | Dashboard     |
      | CPU / Memory  |
      | Disk / Network|
      +---------------+
              |
              v
      +---------------+
      | Metrics       |
      | Provider      |
      +---------------+
              |
              v
      +---------------+
      | Pulse Agent   |
      |---------------|
      | CPU Collector |
      | Memory        |
      | Disk          |
      | Network       |
      | System        |
      +---------------+
              |
              v
        Local Machine
```

### Component Responsibilities

#### Pulse Agent

The agent is responsible for collecting host-level metrics.

- Read system information using OS-level APIs.
- Collect CPU, memory, disk, network, and load metrics.
- Convert collected values into a consistent metric structure.
- Handle unsupported metrics and collection errors.
- Support a configurable collection interval.

#### Metrics Provider

Provides a boundary between the TUI and the metrics collection logic.

- Expose a consistent interface for requesting metrics.
- Keep the TUI independent of collector implementation details.
- Make it easier to introduce gRPC communication in Milestone 2.

For v0.1, the agent and TUI can run in the same process through an in-process interface. A separate agent process will require an IPC or network transport when introduced.

#### Pulse TUI

The TUI is responsible for presenting collected metrics.

- Request metrics from the provider.
- Render the dashboard.
- Refresh the displayed data periodically.
- Show errors and unavailable metrics.
- Handle keyboard input and navigation.

## 4. Technology Stack

| Technology | Purpose |
|---|---|
| Go | Main programming language |
| gopsutil | Host system metrics |
| Bubble Tea | TUI application framework |
| Lip Gloss | Terminal styling and layout |
| Bubbles | Reusable TUI components |
| slog | Structured logging |
| YAML | Configuration format |

## 5. Project Structure

```text
pulse/
├── cmd/
│   └── pulse/
│       └── main.go
├── internal/
│   ├── agent/
│   │   └── agent.go
│   ├── collector/
│   │   ├── cpu/
│   │   ├── memory/
│   │   ├── disk/
│   │   ├── network/
│   │   └── system/
│   ├── metrics/
│   │   └── model.go
│   ├── provider/
│   │   └── provider.go
│   └── tui/
│       ├── model.go
│       ├── update.go
│       ├── view.go
│       └── components/
├── configs/
│   └── config.yaml
├── go.mod
└── README.md
```

## 6. Implementation Plan

### Step 1 – Project Initialization

- Initialize the Go module.
- Set up the project structure.
- Add the required dependencies.
- Create the application entry point.

### Step 2 – Metric Collection

- Implement CPU collection.
- Implement memory collection.
- Implement disk collection.
- Implement network collection.
- Implement system information collection.
- Define a common metric data model.

### Step 3 – Agent

- Create the agent responsible for coordinating collectors.
- Implement periodic metric collection.
- Add error handling.
- Make the collection interval configurable.

### Step 4 – TUI Dashboard

- Initialize the Bubble Tea application.
- Create the dashboard layout.
- Display CPU, memory, disk, network, and system information.
- Add visual usage indicators.

### Step 5 – Connect Agent and TUI

- Define the Metrics Provider interface.
- Connect the TUI to the agent through the in-process provider.
- Request and display updated metrics.

### Step 6 – Live Dashboard

- Implement periodic refresh.
- Add CPU and memory visualizations.
- Display network throughput.
- Improve layout and keyboard navigation.

### Step 7 – Testing and Refinement

- Test individual collectors.
- Test metric collection and provider behavior.
- Test TUI updates and error handling.
- Check resource usage and stability.

## 7. Acceptance Criteria

Milestone 1 is complete when:

- Pulse can collect the supported local host metrics.
- The TUI displays the collected metrics correctly.
- Dashboard data refreshes periodically (default: 1 second).
- Collection errors do not crash the application.
- Collectors, agent, provider, and TUI have separate responsibilities.
- The codebase is structured for future extensions.
- The application runs successfully on the intended development operating systems.

## 8. Out of Scope

The following features are intentionally excluded from v0.1:

- Remote machine monitoring.
- gRPC and Protocol Buffers.
- Go runtime monitoring.
- JVM monitoring.
- Prometheus and Spring Boot Actuator integrations.
- Docker and Kubernetes monitoring.
- Historical metric storage.
- Alerting and notifications.
- Authentication and distributed agent management.

## 9. Future Direction

After completing Milestone 1, Pulse will evolve from a local system monitor into a distributed observability platform.

Future milestones will introduce remote agents, gRPC communication, application runtime metrics, external integrations, SDKs, container monitoring, and Kubernetes support.

**Milestone 1 principle:** Build a reliable local monitoring foundation before introducing distributed communication and application-level observability.
