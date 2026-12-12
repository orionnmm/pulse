package network

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/net"
)

type Collector struct {
	mu       sync.Mutex
	prevIO   map[string]net.IOCountersStat
	prevTime time.Time
}

func NewCollector() *Collector {
	return &Collector{
		prevIO: make(map[string]net.IOCountersStat),
	}
}

func (c *Collector) Collect(ctx context.Context) ([]metrics.Network, error) {
	ifaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		return []metrics.Network{}, fmt.Errorf("[ERROR]: net interface load: %w", err)
	}

	ifacesStat := make(map[string]net.InterfaceStat, len(ifaces))
	for _, i := range ifaces {
		ifacesStat[i.Name] = i
	}

	icounters, err := net.IOCounters(true)
	if err != nil {
		return []metrics.Network{}, fmt.Errorf("[ERROR]: net counters: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(c.prevTime).Seconds()
	var results []metrics.Network

	currMap := make(map[string]net.IOCountersStat, len(icounters))

	for _, curr := range icounters {
		isUp := false
		currMap[curr.Name] = curr

		// skip virtual container bridges/veth pairs to keep the TUI focused
		if strings.HasPrefix(curr.Name, "veth") || strings.HasPrefix(curr.Name, "br-") {
			continue
		}

		if info, ok := ifacesStat[curr.Name]; ok {
			// Skip loopback interfaces (e.g., "lo", "lo0")
			if slices.Contains(info.Flags, "loopback") {
				continue
			}
			isUp = slices.Contains(info.Flags, "up")
		}

		n := metrics.Network{
			Interface:     curr.Name,
			BytesSent:     curr.BytesSent,
			BytesReceived: curr.BytesRecv,
			ErrorsIn:      curr.Errin,
			ErrorsOut:     curr.Errout,
			DropsIn:       curr.Dropin,
			DropsOut:      curr.Dropout,
			IsUp:          isUp,
		}

		// Calculate per-second upload/download and packet rates from previous snapshot
		if prev, hasPrev := c.prevIO[curr.Name]; hasPrev && elapsed > 0 {
			if curr.BytesSent >= prev.BytesSent {
				n.UploadBytesPerSecond = float64(curr.BytesSent-prev.BytesSent) / elapsed
			}
			if curr.BytesRecv >= prev.BytesRecv {
				n.DownloadBytesPerSecond = float64(curr.BytesRecv-prev.BytesRecv) / elapsed
			}
			if curr.PacketsSent >= prev.PacketsSent {
				n.PacketsSentPerSecond = float64(curr.PacketsSent-prev.PacketsSent) / elapsed
			}
			if curr.PacketsRecv >= prev.PacketsRecv {
				n.PacketsReceivedPerSecond = float64(curr.PacketsRecv-prev.PacketsRecv) / elapsed
			}
		}

		results = append(results, n)
	}
	c.prevIO = currMap
	c.prevTime = now
	return results, nil
}
