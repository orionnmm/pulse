package agent

import (
	"context"
	"sync"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
)

type CPUCollector interface {
	Collect(ctx context.Context) (metrics.CPU, error)
}

type MemoryCollector interface {
	Collect(ctx context.Context) (metrics.Memory, error)
}

type DiskCollector interface {
	Collect(ctx context.Context) ([]metrics.Disk, error)
}

type NetworkCollector interface {
	Collect(ctx context.Context) ([]metrics.Network, error)
}

type SystemInfoCollector interface {
	Collect(ctx context.Context) (metrics.SystemInfo, error)
}

type Agent struct {
	cpu     CPUCollector
	memory  MemoryCollector
	disk    DiskCollector
	network NetworkCollector
	system  SystemInfoCollector
}

func NewAgent(
	cpu CPUCollector,
	memory MemoryCollector,
	disk DiskCollector,
	network NetworkCollector,
	system SystemInfoCollector,
) *Agent {
	return &Agent{
		cpu:     cpu,
		memory:  memory,
		disk:    disk,
		network: network,
		system:  system,
	}
}

func (a *Agent) Collect(ctx context.Context) CollectionResult {
	collectedAt := time.Now()

	result := CollectionResult{
		Metrics: metrics.SystemMetrics{
			SystemInfo: metrics.SystemInfo{
				Timestamp: collectedAt,
			},
		},
		Errors:      make(map[string]error),
		CollectedAt: collectedAt,
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Record a collector error safely
	recordErrors := func(name string, err error) {
		if err == nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		result.Errors[name] = err
	}

	// Collect CPU metrics.
	wg.Add(1)
	go func() {
		defer wg.Done()
		value, err := a.cpu.Collect(ctx)
		if err != nil {
			recordErrors("cpu", err)
			return
		}
		result.Metrics.CPU = value
	}()

	// Collect Memory metrics.
	wg.Add(1)
	go func() {
		defer wg.Done()
		value, err := a.memory.Collect(ctx)
		if err != nil {
			recordErrors("memory", err)
			return
		}
		result.Metrics.Memory = value
	}()

	// Collect Disk metrics.
	wg.Add(1)
	go func() {
		defer wg.Done()
		value, err := a.disk.Collect(ctx)
		if err != nil {
			recordErrors("disk", err)
			return
		}
		result.Metrics.Disks = value
	}()

	// Collect Network metrics.
	wg.Add(1)
	go func() {
		defer wg.Done()
		value, err := a.network.Collect(ctx)
		if err != nil {
			recordErrors("network", err)
			return
		}
		result.Metrics.Networks = value
	}()

	// Collect system info.
	wg.Add(1)
	go func() {
		defer wg.Done()
		value, err := a.system.Collect(ctx)
		if err != nil {
			recordErrors("system info", err)
			return
		}
		value.Timestamp = collectedAt
		result.Metrics.SystemInfo = value
	}()

	wg.Wait()
	return result
}
