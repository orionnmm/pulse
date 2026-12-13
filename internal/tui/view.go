package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/orionnmm/pulse/internal/metrics"
)

func (m Model) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("PULSE"))
	b.WriteString("  ")
	b.WriteString(subtitleStyle.Render("System Observability"))
	if m.metrics != nil {
		b.WriteString("  ")
		b.WriteString(mutedStyle.Render(m.metrics.SystemInfo.Hostname))
	}
	b.WriteString("\n")

	for i, name := range pageNames {
		if Page(i) == m.page {
			b.WriteString(activeTabStyle.Render(fmt.Sprintf("%d %s", i+1, name)))
		} else {
			b.WriteString(tabStyle.Render(fmt.Sprintf("%d %s", i+1, name)))
		}
	}
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", maxInt(20, m.width)))
	b.WriteString("\n")

	body := m.renderPage()
	lines := strings.Split(body, "\n")
	available := m.height - 5
	if available < 5 {
		available = 20
	}
	maxScroll := len(lines) - available
	if maxScroll < 0 {
		maxScroll = 0
	}
	start := m.scroll
	if start > maxScroll {
		start = maxScroll
	}
	if start < 0 {
		start = 0
	}
	end := start + available
	if end > len(lines) {
		end = len(lines)
	}
	b.WriteString(strings.Join(lines[start:end], "\n"))

	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", maxInt(20, m.width)))
	if m.lastUpdated.IsZero() {
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("Collecting metrics..."))
	} else {
		b.WriteString("\n")
		b.WriteString(footerStyle.Render(fmt.Sprintf(
			"Updated %s  •  ↑↓ scroll/select  •  1-6 pages  •  Tab switch  •  q quit",
			m.lastUpdated.Format("15:04:05"),
		)))
	}
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(warningStyle.Render("Some collectors reported errors: " + m.err.Error()))
	}
	return b.String()
}

func (m Model) renderPage() string {
	if m.loading && m.metrics == nil {
		return "Collecting system metrics..."
	}
	if m.metrics == nil {
		if m.err != nil {
			return "No metrics available.\n" + m.err.Error()
		}
		return "Waiting for metrics..."
	}

	switch m.page {
	case PageCPU:
		return m.cpuPage()
	case PageMemory:
		return m.memoryPage()
	case PageDisk:
		return m.diskPage()
	case PageNetwork:
		return m.networkPage()
	case PageSystem:
		return m.systemPage()
	default:
		return m.homePage()
	}
}

func (m Model) homePage() string {
	s := m.metrics
	var b strings.Builder
	b.WriteString(sectionStyle.Render("SYSTEM OVERVIEW"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("%s  %s  •  Uptime: %s\n\n",
		s.SystemInfo.Hostname, s.SystemInfo.Platform, formatUptime(s.SystemInfo.Uptime)))

	b.WriteString(panel("CPU", fmt.Sprintf(
		"%s  %.1f%%\n%s\nLoad: %.2f / %.2f / %.2f\nCores: %d logical / %d physical",
		"Usage", s.CPU.UsagePercent, sparkline(m.cpuHistory),
		s.CPU.Load1, s.CPU.Load5, s.CPU.Load15,
		s.CPU.LogicalCores, s.CPU.PhysicalCores), 44))
	b.WriteString("\n")
	b.WriteString(panel("MEMORY", fmt.Sprintf(
		"Usage: %.1f%%\n%s\nUsed: %s / Total: %s\nAvailable: %s",
		s.Memory.UsagePercent, sparkline(m.memoryHistory),
		bytesHuman(s.Memory.UsedBytes), bytesHuman(s.Memory.TotalBytes),
		bytesHuman(s.Memory.AvailableBytes)), 44))
	b.WriteString("\n")
	b.WriteString(panel("DISK", fmt.Sprintf(
		"Volumes: %d\nAverage capacity used: %.1f%%\n%s\nPress 4 for mountpoint details",
		len(s.Disks), averageDiskUsage(s.Disks), sparkline(m.diskHistory)), 44))
	b.WriteString("\n")
	b.WriteString(panel("NETWORK", fmt.Sprintf(
		"Interfaces: %d\nDownload: %s/s\nUpload: %s/s\n%s",
		len(s.Networks), rateHuman(totalDownload(s.Networks)),
		rateHuman(totalUpload(s.Networks)),
		sparkline(m.downloadHistory)), 44))
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("Choose a resource page with keys 2–6 for detailed metrics and history."))
	return b.String()
}

func (m Model) cpuPage() string {
	c := m.metrics.CPU
	var b strings.Builder
	b.WriteString(sectionStyle.Render("CPU DETAILS"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("Overall usage: %.2f%%\n%s\n\n", c.UsagePercent, sparkline(m.cpuHistory)))
	b.WriteString(fmt.Sprintf("User: %.2f%%   System: %.2f%%   I/O wait: %.2f%%   Steal: %.2f%%\n",
		c.UserPercent, c.SystemPercent, c.IOWaitPercent, c.StealPercent))
	b.WriteString(fmt.Sprintf("Load average: %.2f  %.2f  %.2f\n", c.Load1, c.Load5, c.Load15))
	b.WriteString(fmt.Sprintf("Logical cores: %d   Physical cores: %d   Frequency: %.0f MHz\n\n",
		c.LogicalCores, c.PhysicalCores, c.FrequencyMHz))
	b.WriteString(sectionStyle.Render("PER-CORE USAGE"))
	b.WriteString("\n")
	for i, usage := range c.CoreUsage {
		b.WriteString(fmt.Sprintf("Core %02d  %6.2f%%  %s\n", i, usage, bar(usage, 30)))
	}
	return b.String()
}

func (m Model) memoryPage() string {
	x := m.metrics.Memory
	var b strings.Builder
	b.WriteString(sectionStyle.Render("MEMORY DETAILS"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("RAM usage: %.2f%%\n%s\n\n", x.UsagePercent, sparkline(m.memoryHistory)))
	b.WriteString(fmt.Sprintf("Total:      %s\nUsed:       %s\nAvailable:  %s\nFree:       %s\nCached:     %s\nBuffers:    %s\n",
		bytesHuman(x.TotalBytes), bytesHuman(x.UsedBytes), bytesHuman(x.AvailableBytes),
		bytesHuman(x.FreeBytes), bytesHuman(x.CachedBytes), bytesHuman(x.BuffersBytes)))
	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("SWAP"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Total: %s\nUsed: %s\nUsage: %.2f%%\n",
		bytesHuman(x.SwapTotalBytes), bytesHuman(x.SwapUsedBytes), x.SwapPercent))
	return b.String()
}

func (m Model) diskPage() string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("DISK VOLUMES"))
	b.WriteString("\n")
	if len(m.metrics.Disks) == 0 {
		return b.String() + "No disk metrics available."
	}
	for i, d := range m.metrics.Disks {
		marker := " "
		if i == m.selectedDisk {
			marker = ">"
		}
		b.WriteString(fmt.Sprintf("%s %-24s %6.2f%%  %s / %s\n",
			marker, truncate(d.Mountpoint, 24), d.UsagePercent,
			bytesHuman(d.UsedBytes), bytesHuman(d.TotalBytes)))
	}
	if m.selectedDisk >= 0 && m.selectedDisk < len(m.metrics.Disks) {
		d := m.metrics.Disks[m.selectedDisk]
		b.WriteString("\n")
		b.WriteString(sectionStyle.Render("SELECTED VOLUME"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("Device: %s\nMountpoint: %s\nFilesystem: %s\n",
			d.Device, d.Mountpoint, d.Filesystem))
		b.WriteString(fmt.Sprintf("Total: %s\nUsed: %s\nAvailable: %s\nUsage: %.2f%%\n",
			bytesHuman(d.TotalBytes), bytesHuman(d.UsedBytes),
			bytesHuman(d.AvailableBytes), d.UsagePercent))
		b.WriteString(fmt.Sprintf("Read: %.2f B/s   Write: %.2f B/s\n",
			d.ReadBytesPerSecond, d.WriteBytesPerSecond))
		b.WriteString(fmt.Sprintf("Read IOPS: %.2f   Write IOPS: %.2f\n",
			d.ReadOpsPerSecond, d.WriteOpsPerSecond))
	}
	b.WriteString("\nUse ↑/↓ to select a volume.")
	return b.String()
}

func (m Model) networkPage() string {
	var b strings.Builder
	ns := m.metrics.Networks
	b.WriteString(sectionStyle.Render("NETWORK INTERFACES"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Total download: %s/s    Total upload: %s/s\n\n",
		rateHuman(totalDownload(ns)), rateHuman(totalUpload(ns))))
	b.WriteString("  INTERFACE       DOWNLOAD       UPLOAD       STATUS\n")
	for i, n := range ns {
		marker := " "
		if i == m.selectedNetwork {
			marker = ">"
		}
		status := "DOWN"
		if n.IsUp {
			status = "UP"
		}
		b.WriteString(fmt.Sprintf("%s %-14s %-14s %-12s %s\n",
			marker, n.Interface, rateHuman(n.DownloadBytesPerSecond),
			rateHuman(n.UploadBytesPerSecond), status))
	}
	if m.selectedNetwork >= 0 && m.selectedNetwork < len(ns) {
		n := ns[m.selectedNetwork]
		b.WriteString("\n")
		b.WriteString(sectionStyle.Render("SELECTED INTERFACE"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("Name: %s   Status: %t\n", n.Interface, n.IsUp))
		b.WriteString(fmt.Sprintf("Bytes received: %s   Bytes sent: %s\n",
			bytesHuman(n.BytesReceived), bytesHuman(n.BytesSent)))
		b.WriteString(fmt.Sprintf("Download: %s/s   Upload: %s/s\n",
			rateHuman(n.DownloadBytesPerSecond), rateHuman(n.UploadBytesPerSecond)))
		b.WriteString(fmt.Sprintf("Packets received/s: %.2f   Packets sent/s: %.2f\n",
			n.PacketsReceivedPerSecond, n.PacketsSentPerSecond))
		b.WriteString(fmt.Sprintf("Errors in/out: %d / %d   Drops in/out: %d / %d\n",
			n.ErrorsIn, n.ErrorsOut, n.DropsIn, n.DropsOut))
	}
	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("TRAFFIC HISTORY (aggregate)"))
	b.WriteString("\nDownload KB/s  " + sparkline(m.downloadHistory) + "\n")
	b.WriteString("Upload KB/s    " + sparkline(m.uploadHistory) + "\n")
	b.WriteString(mutedStyle.Render("Use ↑/↓ to select an interface."))
	return b.String()
}

func (m Model) systemPage() string {
	s := m.metrics.SystemInfo
	return sectionStyle.Render("SYSTEM INFORMATION") + "\n\n" +
		fmt.Sprintf("Hostname:  %s\nOS:        %s\nPlatform:  %s\nUptime:    %s\nCollected: %s\n",
			s.Hostname, s.OS, s.Platform, formatUptime(s.Uptime),
			s.Timestamp.Format("2006-01-02 15:04:05"))
}

func panel(title, body string, width int) string {
	content := sectionStyle.Render(title) + "\n" + body
	return panelStyle.Width(width).Render(content)
}

func sparkline(values []float64) string {
	if len(values) == 0 {
		return mutedStyle.Render("waiting for history...")
	}
	levels := []rune("▁▂▃▄▅▆▇█")
	minV, maxV := values[0], values[0]
	for _, v := range values {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	out := make([]rune, len(values))
	for i, v := range values {
		idx := 0
		if maxV > minV {
			idx = int((v - minV) / (maxV - minV) * float64(len(levels)-1))
		} else if maxV > 0 {
			idx = len(levels) - 1
		}
		out[i] = levels[idx]
	}
	return string(out)
}

func bar(value float64, width int) string {
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	filled := int(value / 100 * float64(width))
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

func bytesHuman(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func rateHuman(n float64) string {
	if n < 1024 {
		return fmt.Sprintf("%.2f B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.2f KB", n/1024)
	}
	return fmt.Sprintf("%.2f MB", n/(1024*1024))
}

func formatUptime(seconds uint64) string {
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm %ds", hours, minutes, secs)
}

func totalDownload(ns []metrics.Network) float64 {
	var total float64
	for _, n := range ns {
		total += n.DownloadBytesPerSecond
	}
	return total
}

func totalUpload(ns []metrics.Network) float64 {
	var total float64
	for _, n := range ns {
		total += n.UploadBytesPerSecond
	}
	return total
}

func averageDiskUsage(ds []metrics.Disk) float64 {
	if len(ds) == 0 {
		return 0
	}
	var total float64
	for _, d := range ds {
		total += d.UsagePercent
	}
	return total / float64(len(ds))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Keep the terminal model compatible with the standard Bubble Tea v1 API.
var _ tea.Model = Model{}
