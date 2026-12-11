package metrics

import "time"

type SystemMetrics struct {
	SystemInfo SystemInfo
	CPU        CPU
	Memory     Memory
	Disks      []Disk
	Networks   []Network
}

type SystemInfo struct {
	Hostname  string
	OS        string
	Platform  string
	Uptime    uint64
	Timestamp time.Time
}

type CPU struct {
	UsagePercent float64
	CoreUsage    []float64

	// UserPercent   float64 // App/user-space CPU %
	// SystemPercent float64 // Kernel/OS CPU %
	// IOWaitPercent float64 // Waiting on disk/network I/O %
	// StealPercent  float64 // Hypervisor steal % (crucial on cloud VMs)

	// // System queue & hardware info
	// Load1         float64 // 1-minute load average
	// Load5         float64 // 5-minute load average
	// Load15        float64 // 15-minute load average
	// LogicalCores  int     // Threads (e.g., runtime.NumCPU())
	// PhysicalCores int     // Physical cores
	// FrequencyMHz  float64 // Current clock speed
}

type Memory struct {
	// RAM
	TotalBytes     uint64  // Total installed physical RAM
	UsedBytes      uint64  // RAM actively used by OS & apps
	AvailableBytes uint64  // RAM immediately available without swapping
	UsagePercent   float64 // (UsedBytes / TotalBytes) * 100

	// Kernel cache & free breakdown
	FreeBytes    uint64 // Completely unallocated RAM
	CachedBytes  uint64 // Page cache (reclaimable by apps)
	BuffersBytes uint64 // Kernel filesystem block buffers

	// Swap space (critical for catching OOM pressure early)
	SwapTotalBytes uint64  // Total swap capacity
	SwapUsedBytes  uint64  // Swap currently in use
	SwapPercent    float64 // Swap utilization %
}

type Disk struct {
	// Partition & Capacity
	Device         string  // Device path (e.g., "/dev/nvme0n1p2")
	Mountpoint     string  // Mount path (e.g., "/", "/var/lib/docker")
	Filesystem     string  // FS type (e.g., "ext4", "btrfs", "xfs")
	TotalBytes     uint64  // Total partition size
	UsedBytes      uint64  // Space currently used
	AvailableBytes uint64  // Space available to non-root users
	UsagePercent   float64 // Space used %

	// Live Disk I/O rates (calculated from counter deltas)
	ReadBytesPerSecond  float64 // Live read throughput (B/s)
	WriteBytesPerSecond float64 // Live write throughput (B/s)
	ReadOpsPerSecond    float64 // Read IOPS
	WriteOpsPerSecond   float64 // Write IOPS

	// // Health & metadata
	InodesPercent float64 // Inode usage % (catching "disk full" when bytes remain)
}

type Network struct {
	// Your current fields (Interface & Bandwidth)
	Interface              string  // NIC name (e.g., "eth0", "wlan0")
	BytesSent              uint64  // Cumulative bytes transmitted
	BytesReceived          uint64  // Cumulative bytes received
	UploadBytesPerSecond   float64 // Live TX throughput (B/s)
	DownloadBytesPerSecond float64 // Live RX throughput (B/s)

	// Packet rates & health
	PacketsSentPerSecond     float64 // Live TX packets/sec
	PacketsReceivedPerSecond float64 // Live RX packets/sec
	ErrorsIn                 uint64  // Cumulative RX errors
	ErrorsOut                uint64  // Cumulative TX errors
	DropsIn                  uint64  // Cumulative dropped incoming packets
	DropsOut                 uint64  // Cumulative dropped outgoing packets
	IsUp                     bool    // Interface link status (up/down)
}
