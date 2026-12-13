package system

import (
	"context"
	"fmt"

	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/host"
)

type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) Collect(ctx context.Context) (metrics.SystemInfo, error) {
	info, err := host.InfoWithContext(ctx)
	if err != nil {
		return metrics.SystemInfo{}, fmt.Errorf("collect system info: %w", err)
	}

	return metrics.SystemInfo{
		Hostname:        info.Hostname,
		OS:              info.OS,
		Distribution:    info.Platform,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		Uptime:          info.Uptime,
	}, nil
}
