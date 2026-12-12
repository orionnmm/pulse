package cpu

import (
	"context"
	"fmt"
	"sync"

	"github.com/orionnmm/pulse/internal/metrics"
	gocpu "github.com/shirou/gopsutil/v4/cpu"
	goload "github.com/shirou/gopsutil/v4/load"
)

type Collector struct {
	mu        sync.Mutex
	prevTimes map[string]gocpu.TimesStat
}

func NewCollector() *Collector {
	return &Collector{
		prevTimes: make(map[string]gocpu.TimesStat),
	}
}

func (c *Collector) Collect(ctx context.Context) (metrics.CPU, error) {
	// 1. Collect cumulative CPU time counters for each logical CPU.
	times, err := gocpu.TimesWithContext(ctx, true)
	if err != nil {
		return metrics.CPU{}, fmt.Errorf("collect CPU times: %w", err)
	}

	if len(times) == 0 {
		return metrics.CPU{}, fmt.Errorf("no CPU time data returned")
	}

	// 2. Calculate CPU usage from the current and previous snapshots.
	c.mu.Lock()

	result := metrics.CPU{
		CoreUsage: make([]float64, len(times)),
	}

	var totalDelta cpuDelta

	for i, current := range times {
		previous, exists := c.prevTimes[current.CPU]
		if !exists {
			continue
		}

		delta, valid := calculateDelta(current, previous)
		if !valid {
			continue
		}

		result.CoreUsage[i] = percentage(delta.busy(), delta.total())
		totalDelta.add(delta)
	}

	// Save the current snapshot for the next collection.
	c.prevTimes = make(map[string]gocpu.TimesStat, len(times))
	for _, current := range times {
		c.prevTimes[current.CPU] = current
	}

	c.mu.Unlock()

	// 3. Calculate overall CPU usage and CPU time categories.
	result.UsagePercent = percentage(totalDelta.busy(), totalDelta.total())
	result.UserPercent = percentage(totalDelta.user, totalDelta.total())
	result.SystemPercent = percentage(totalDelta.system, totalDelta.total())
	result.IOWaitPercent = percentage(totalDelta.iowait, totalDelta.total())
	result.StealPercent = percentage(totalDelta.steal, totalDelta.total())

	// 4. Collect logical and physical CPU core counts.
	logical, err := gocpu.CountsWithContext(ctx, true)
	if err != nil {
		return metrics.CPU{}, fmt.Errorf("collect logical CPU count: %w", err)
	}
	result.LogicalCores = logical

	physical, err := gocpu.CountsWithContext(ctx, false)
	if err == nil {
		result.PhysicalCores = physical
	}

	// 5. Collect CPU frequency.
	cpuInfo, err := gocpu.InfoWithContext(ctx)
	if err == nil && len(cpuInfo) > 0 {
		var totalFrequency float64
		var count int

		for _, info := range cpuInfo {
			if info.Mhz > 0 {
				totalFrequency += info.Mhz
				count++
			}
		}

		if count > 0 {
			result.FrequencyMHz = totalFrequency / float64(count)
		}
	}

	// 6. Collect system load averages.
	// Load average is not supported on every operating system.
	load, err := goload.AvgWithContext(ctx)
	if err == nil {
		result.Load1 = load.Load1
		result.Load5 = load.Load5
		result.Load15 = load.Load15
	}

	return result, nil
}

// cpuDelta represents CPU time spent in different categories
// between two snapshots.
type cpuDelta struct {
	user   float64
	system float64
	idle   float64
	iowait float64
	steal  float64
}

// Calculate the difference between current and previous CPU counters.
func calculateDelta(current, previous gocpu.TimesStat) (cpuDelta, bool) {
	values := []float64{
		current.User - previous.User,
		current.Nice - previous.Nice,
		current.System - previous.System,
		current.Irq - previous.Irq,
		current.Softirq - previous.Softirq,
		current.Idle - previous.Idle,
		current.Iowait - previous.Iowait,
		current.Steal - previous.Steal,
	}

	// A counter reset or inconsistent snapshot makes this delta invalid.
	for _, value := range values {
		if value < 0 {
			return cpuDelta{}, false
		}
	}

	return cpuDelta{
		user:   values[0] + values[1],
		system: values[2] + values[3] + values[4],
		idle:   values[5],
		iowait: values[6],
		steal:  values[7],
	}, true
}

// Total CPU time across all categories.
func (d cpuDelta) total() float64 {
	return d.user + d.system + d.idle + d.iowait + d.steal
}

// Busy CPU time excludes idle and I/O wait.
func (d cpuDelta) busy() float64 {
	return d.user + d.system + d.steal
}

// Add another CPU's delta to the aggregate.
func (d *cpuDelta) add(other cpuDelta) {
	d.user += other.user
	d.system += other.system
	d.idle += other.idle
	d.iowait += other.iowait
	d.steal += other.steal
}

// Safely calculate a percentage.
func percentage(value, total float64) float64 {
	if total <= 0 {
		return 0
	}

	return value / total * 100
}
