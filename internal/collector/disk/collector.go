package disk

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/orionnmm/pulse/internal/metrics"
	godisk "github.com/shirou/gopsutil/v4/disk"
)

type Collector struct {
	mu       sync.Mutex
	prevIO   map[string]godisk.IOCountersStat
	prevTime time.Time
}

func NewCollector() *Collector {
	return &Collector{
		prevIO: make(map[string]godisk.IOCountersStat),
	}
}

func (c *Collector) Collect(ctx context.Context) ([]metrics.Disk, error) {
	// get physical partitions, (false = ignore virtual FS like tmpfs/proc)
	partitions, err := godisk.Partitions(false)
	if err != nil {
		return []metrics.Disk{}, fmt.Errorf("load partitions : %w", err)
	}

	ioCounters, err := godisk.IOCounters()
	if err != nil {
		log.Printf("[WARN] I/O counters : %v", err)
		// Some containers/OSes restrict diskstats; continue with capacity data
		ioCounters = make(map[string]godisk.IOCountersStat)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(c.prevTime).Seconds()
	var results []metrics.Disk

	for _, p := range partitions {
		// Skip snap/loop devices on Linux to keep TUI clean
		if strings.HasPrefix(p.Device, "/dev/loop") {
			continue
		}

		// Get capacity and inode stats for the mountpoint
		usage, err := godisk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}

		d := metrics.Disk{
			Device:         p.Device,
			Mountpoint:     p.Mountpoint,
			Filesystem:     p.Fstype,
			TotalBytes:     usage.Total,
			UsedBytes:      usage.Used,
			AvailableBytes: usage.Free,
			UsagePercent:   usage.UsedPercent,
			InodesPercent:  usage.InodesUsedPercent,
		}

		devName := filepath.Base(p.Device)

		if curr, ok := ioCounters[devName]; ok {
			if prev, hadPrev := c.prevIO[devName]; hadPrev && elapsed > 0 {
				// Guard against counter resets
				if curr.ReadBytes >= prev.ReadBytes {
					d.ReadBytesPerSecond = float64(curr.ReadBytes-prev.ReadBytes) / elapsed
				}
				if curr.WriteBytes >= prev.WriteBytes {
					d.WriteBytesPerSecond = float64(curr.WriteBytes-prev.WriteBytes) / elapsed
				}
				if curr.ReadCount >= prev.ReadCount {
					d.ReadOpsPerSecond = float64(curr.ReadCount-prev.ReadCount) / elapsed
				}
				if curr.WriteCount >= prev.WriteCount {
					d.WriteOpsPerSecond = float64(curr.WriteCount-prev.WriteCount) / elapsed
				}
			}
		}

		results = append(results, d)
	}

	// Save snapshot for the next tick
	c.prevIO = ioCounters
	c.prevTime = now

	return results, nil
}
