package memory

import (
	"context"
	"fmt"

	"github.com/orionnmm/pulse/internal/metrics"
	gomem "github.com/shirou/gopsutil/v4/mem"
)

type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) Collect(ctx context.Context) (metrics.Memory, error) {
	memstat, err := gomem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return metrics.Memory{}, fmt.Errorf(
			"collect memory usage: %w", err,
		)
	}

	swapUsed := memstat.SwapTotal - memstat.SwapFree

	var swapPercent float64
	if memstat.SwapTotal > 0 {
		swapPercent = float64(swapUsed) /
			float64(memstat.SwapTotal) * 100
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
		SwapUsedBytes:  swapUsed,
		SwapPercent:    swapPercent,
	}, nil
}
