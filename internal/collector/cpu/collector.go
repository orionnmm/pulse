package cpu

import (
	"context"
	"fmt"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
	gocpu "github.com/shirou/gopsutil/v4/cpu"
)

type Collector struct {
	interval time.Duration
}

func NewCollector() *Collector {
	return &Collector{
		interval: time.Second,
	}
}

func (c *Collector) Collect(ctx context.Context) (metrics.CPU, error) {
	percentages, err := gocpu.PercentWithContext(ctx, c.interval, true)
	if err != nil {
		return metrics.CPU{}, fmt.Errorf("collect CPU usage : %w", err)
	}

	if len(percentages) == 0 {
		return metrics.CPU{}, fmt.Errorf("no CPU usage data returned")
	}

	// Calculate average CPU useage across all cores.
	var total float64
	for _, percentage := range percentages {
		total += percentage
	}

	average := total / float64(len(percentages))

	return metrics.CPU{
		UsagePercent: average,
		CoreUsage:    percentages,
	}, nil
}
