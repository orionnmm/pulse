# Pulse – Overall Project Milestones

## Project Goal

Build **Pulse**, a terminal-first observability platform using Go. It will monitor system resources, application runtimes, and services through its own agent, SDKs, and integrations.

## Milestones

### Milestone 1 – Local System Monitoring (v0.1)

- Build a Go agent to collect host metrics.
- Collect CPU, memory, disk, network, and load average.
- Build an interactive TUI dashboard.
- Display live metrics with periodic updates.

### Milestone 2 – Remote Monitoring (v0.2)

- Introduce gRPC communication between the agent and TUI.
- Support monitoring remote machines.
- Define the communication protocol using Protocol Buffers.
- Add agent connection management.

### Milestone 3 – Go Runtime Monitoring (v0.3)

- Collect Go runtime metrics.
- Monitor goroutines, heap, memory allocation, and garbage collection.
- Integrate runtime metrics into the dashboard.
- Support monitoring multiple Go applications.

### Milestone 4 – Existing Observability Integrations (v0.4)

- Integrate Prometheus `/metrics` endpoints.
- Support OpenMetrics.
- Integrate Spring Boot Actuator.
- Normalize metrics from different sources into a common data model.

### Milestone 5 – Pulse Go SDK (v0.5)

- Build a reusable Go observability SDK.
- Provide application-level metric collection and instrumentation.
- Expose metrics through gRPC.
- Allow Go applications to integrate with Pulse.

### Milestone 6 – JVM Monitoring (v0.6)

- Monitor JVM runtime metrics.
- Integrate Spring Boot applications.
- Collect heap, non-heap memory, threads, and GC metrics.
- Explore a Java SDK for native instrumentation.

### Milestone 7 – Container Monitoring (v0.7)

- Monitor Docker containers.
- Collect container CPU, memory, network, and disk metrics.
- Associate container metrics with host metrics.

### Milestone 8 – Kubernetes Monitoring (v0.8)

- Monitor Kubernetes clusters and workloads.
- Collect Pod, Deployment, Node, and container metrics.
- Integrate with Kubernetes APIs.
- Support agent deployment inside Kubernetes.

### Milestone 9 – Alerts and Historical Metrics (v0.9)

- Add configurable alert rules.
- Support thresholds and metric conditions.
- Store historical metrics.
- Display metric trends and alert status in the TUI.

### Milestone 10 – Production Readiness (v1.0)

- Add authentication and TLS/mTLS.
- Improve performance and resource efficiency.
- Add configuration management.
- Provide installation and deployment options.
- Add documentation, testing, and release automation.

## Long-Term Vision

Pulse will become a lightweight, extensible observability platform that supports:

- Host and infrastructure monitoring.
- Application runtime monitoring.
- Go and Java applications, with more languages later.
- Prometheus and other existing metrics sources.
- Docker and Kubernetes environments.
- Remote monitoring through secure communication.
- A terminal-first experience.

## Development Principle

Build a working, useful version at every milestone. Keep the architecture modular so new collectors, integrations, and SDKs can be added without redesigning the entire system.
