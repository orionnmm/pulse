package network

import (
	"context"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/net"
)

type Collector struct {
	prevIO   map[string]net.IOCountersStat
	prevTime time.Time
}

func NewCollector() *Collector {
	return &Collector{
		prevIO: make(map[string]net.IOCountersStat),
	}
}

func (c *Collector) Collect(ctx context.Context) ([]metrics.Network, error) {
	// net.InterfaceAddrList
	return nil, nil
}
