# PULSE

<p style="display: flex;" align="center">
  <img src="docs/assets/pulse-banner.png" alt="PULSE — System Observability" width="100%" />
  <!-- <img src="docs/assets/pulse-system-banner.png" alt="PULSE — System Observability" width="100%" /> -->
</p>

<p align="center">
  <strong>A lightweight, terminal-native system and application observability tool.</strong>
</p>

<p align="center">
  Built with Go, Bubble Tea, and gopsutil.
</p>

<p align="center">
  <a href="#overview">Overview</a> •
  <a href="#features">Features</a> •
  <a href="#application-flow">Application Flow</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#application-monitoring">Application Monitoring</a>
</p>

<p align="center">
  <a href="#keyboard-shortcuts">Keyboard Shortcuts</a> •
  <a href="#requirements">Requirements</a> •
  <a href="#installation">Installation</a> •
  <a href="#contributing">Contributing</a> •
  <a href="#license">License</a>
</p>

## Overview

PULSE is a terminal-based observability application designed to monitor server infrastructure and backend applications.

It provides an interactive TUI for monitoring system resources, including CPU, memory, disk, network, and system information.

The current architecture combines the TUI and metric collectors in a single application. The future architecture will introduce independent remote agents, gRPC communication, and application-specific instrumentation libraries.

## Features

### System Monitoring

- **CPU:** Overall usage, per-core usage, load averages, and CPU statistics.
- **Memory:** RAM utilization, available memory, cache, buffers, and swap.
- **Disk:** Mountpoints, filesystem information, capacity, read/write throughput, and IOPS.
- **Network:** Interface status, download/upload throughput, packets, errors, and dropped packets.
- **System:** Hostname, operating system, platform, uptime, and OS-specific ASCII logos.


## Installation

### Curl
```bash
curl -fsSL https://raw.githubusercontent.com/orionnmm/pulse/main/install.sh | sh
```

### Alternative: Download, inspect, then install
```bash
curl -fsSLO https://raw.githubusercontent.com/orionnmm/pulse/main/install.sh

less install.sh

sh install.sh
```

### Homebrew (macOS)

```bash
brew tap orionnmm/tap
brew trust orionnmm/tap
brew install --formula pulse
```

### Debian / Ubuntu

Download the `.deb` package from [GitHub Releases](https://github.com/orionnmm/pulse/releases).

```bash
sudo apt install ./pulse_VERSION_amd64.deb
```

### Manual Installation

Download the binary for your operating system and architecture from:

https://github.com/orionnmm/pulse/releases

Extract the archive and move the `pulse` executable into a directory in your PATH.

### Run PULSE

```bash
pulse
```

### CLI commands

```bash
pulse --version
pulse upgrade
```

`pulse update` is an alias for `pulse upgrade`. On Linux and macOS, the upgrade command downloads the installer, verifies the latest release checksum, and replaces the current executable. Windows users can download the latest release from [GitHub Releases](https://github.com/orionnmm/pulse/releases).


### Terminal Interface

- Interactive terminal dashboard.
- Responsive dashboard layout.
- Real-time metric updates.
- Historical metric sparklines.
- Resource selection and navigation.
- OS-specific system logos.

## Application Flow

The current application collects system metrics locally and presents them through the Bubble Tea interface.

```mermaid
flowchart TD
    A([Start PULSE]) --> B[Initialize TUI]
    B --> C[Initialize Collectors]
    C --> D[Collect System Metrics]

    D --> E[CPU Collector]
    D --> F[Memory Collector]
    D --> G[Disk Collector]
    D --> H[Network Collector]
    D --> I[System Collector]

    E --> J[Aggregate Metrics]
    F --> J
    G --> J
    H --> J
    I --> J

    J --> K[Update Bubble Tea Model]
    K --> L[Render TUI Dashboard]
    L --> M{Next Update?}
    M -->|Yes| D
    M -->|Exit| N([Stop PULSE])
```

## Architecture

### Current Architecture

Currently, PULSE runs as a single Go application. The TUI and collectors share the same process.

```mermaid
flowchart TB
    subgraph PULSE["PULSE Application"]
        direction TB

        subgraph TUI["Terminal Interface"]
            A[Bubble Tea Model]
            B[View Renderer]
            C[Keyboard Handler]
            A --> B
            C --> A
        end

        subgraph CORE["Metrics Collection"]
            D[Agent Collector Manager]

            E[CPU Collector]
            F[Memory Collector]
            G[Disk Collector]
            H[Network Collector]
            I[System Collector]

            D --> E
            D --> F
            D --> G
            D --> H
            D --> I
        end

        J[Metrics Model]

        E --> J
        F --> J
        G --> J
        H --> J
        I --> J

        J --> A
    end

    OS[(Host Operating System)]

    E --> OS
    F --> OS
    G --> OS
    H --> OS
    I --> OS
```

### Future Architecture

The planned architecture separates the PULSE Agent from the PULSE TUI.

Each monitored server will run an independent agent responsible for collecting infrastructure and application metrics.

The TUI will communicate with remote agents through gRPC and Protocol Buffers.

```mermaid
flowchart TB
    subgraph SERVERS["Monitored Servers"]
        direction LR

        subgraph S1["Server 1"]
            A1[PULSE Agent]
            A2[System Collectors]
            A3[Application Collectors]
            A1 --> A2
            A1 --> A3
        end

        subgraph S2["Server 2"]
            B1[PULSE Agent]
            B2[System Collectors]
            B3[Application Collectors]
            B1 --> B2
            B1 --> B3
        end
    end

    subgraph INSTRUMENTATION["Application Instrumentation"]
        C1[Go Library]
        C2[JVM Library]
        C3[Node.js Library]
        C4[ASP.NET Library]
    end

    subgraph COMMUNICATION["Communication Layer"]
        D[gRPC]
        E[Protocol Buffers]
    end

    subgraph CLIENT["PULSE Client"]
        F[Remote Agent Manager]
        G[Metrics Aggregation]
        H[Bubble Tea TUI]
        F --> G
        G --> H
    end

    A1 --> D
    B1 --> D

    C1 --> A3
    C2 --> A3
    C3 --> A3
    C4 --> A3

    D <--> E
    E <--> F
```

## Application Monitoring

PULSE aims to monitor not only infrastructure but also backend application internals.

### Planned Monitoring Targets

| Ecosystem | Metrics |
|---|---|
| Spring Boot | Health, HTTP requests, application metrics |
| JVM | Heap, non-heap, garbage collection, threads |
| HikariCP | Active, idle, pending connections, pool utilization |
| Go | Goroutines, heap, allocations, garbage collection |
| Node.js | Event loop, heap, memory, runtime metrics |
| ASP.NET Core | Runtime, GC, thread pool, HTTP metrics |

### Existing Ecosystem Integration

PULSE intends to integrate with existing monitoring libraries and standards.

| Technology | Purpose |
|---|---|
| Prometheus | Metrics endpoint and scraping |
| Spring Boot Actuator | Application health and metrics |
| Micrometer | JVM and application instrumentation |
| Go Prometheus Client | Go application metrics |
| OpenTelemetry | Standardized telemetry |
| gRPC | Agent and client communication |

### Custom Instrumentation

In addition to existing integrations, PULSE will provide its own instrumentation libraries for deeper runtime visibility.

The intended flow:

```mermaid
flowchart LR
    A[Backend Application] --> B[PULSE Instrumentation Library]
    B --> C[Runtime Metrics]
    C --> D[PULSE Agent]
    D -->|gRPC| E[PULSE TUI]
    E --> F[Application Dashboard]
```

These libraries will focus on language-specific metrics such as JVM internals, HikariCP connection pools, Go goroutines, and Node.js event-loop behavior.

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `1` | Home |
| `2` | CPU |
| `3` | Memory |
| `4` | Disk |
| `5` | Network |
| `6` | System |
| `Tab` / `→` | Go to the next page |
| `Shift+Tab` / `←` | Go to the previous page |
| `↑` / `↓` or `k` / `j` | Select a disk or network interface; scroll other pages |
| `PgUp` / `PgDn` | Scroll up or down by a page |
| `Home` / `End` | Jump to the top or bottom of the current page |
| `s` | Open the monitor switcher |
| `/` | Open the keyboard shortcuts popup |
| `g` | Open the PULSE GitHub page |
| `q` / `Ctrl+C` | Quit |

In the monitor switcher, use `↑` / `↓` or `k` / `j` to choose a monitor, `Enter` to open it, and `Esc` to close the popup. From the shortcuts popup, press `Esc`, `/`, or `Enter` to close it, or `s` to open the monitor switcher.


---

## Requirements

- Go 1.22 or later
- A supported Linux, macOS, or Windows environment
- A terminal that supports ANSI colors and Unicode characters

## Installation

Clone the repository:

```bash
git clone https://github.com/orionnmm/pulse.git
cd pulse
```

Download dependencies:

```bash
go mod tidy
```

Run PULSE:

```bash
go run ./cmd/pulse
```

## Contributing

Contributions, suggestions, and bug reports are welcome.

If you would like to contribute:

1. Fork the repository.
2. Create a feature branch.
3. Commit your changes.
4. Open a Pull Request.

Please keep contributions consistent with the existing project architecture and coding style.

## Author

**orion o_o**

- GitHub: [@orionnmm](https://github.com/orionnmm)

## License

PULSE is licensed under the MIT License.

See the [LICENSE](LICENSE) file for details.

## Acknowledgments

PULSE is built with these great projects:

- [Go](https://go.dev/) — Programming language.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — Terminal UI framework.
- [gopsutil](https://github.com/shirou/gopsutil) — Cross-platform system and process metrics.

---

<p align="center">
  Made with ❤️ and Go.
</p>

