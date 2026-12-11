package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
	gomem "github.com/shirou/gopsutil/v4/mem"
)

type Collector struct {
	interval time.Time
}

func NewCollector() *Collector {
	return &Collector{
		interval: time.Second,
	}
}

func (c *Collector) Collect(ctx context.Context) (metrics.Memory, error) {
	memstat, err := gomem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return metrics.Memory{}, fmt.Errorf("collect memory usage: %w", err)
	}

	return metrics.Memory{
		TotalBytes:     memstat.Total,
		UsedBytes:      memstat.Used,
		AvailableBytes: memstat.Available,
		UsagePercent:   memstat.UsedPercent,
		FreeBytes:      memstat.Free,
		CachedBytes:    memstat.Cached,
		BuffersBytes:   memstat.Buffers,
		SwapTotalBytes: memstat.SwapTotal,
		SwapUsedBytes:  memstat.SwapTotal - memstat.SwapFree,
		SwapPercent:    float64((memstat.SwapTotal-memstat.SwapFree)/memstat.SwapTotal) * 100,
	}, nil
}
