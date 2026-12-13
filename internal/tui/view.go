package tui

import (
	"embed"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
			"Updated %s  •  ↑↓ scroll/select  •  1-6 pages  •  Tab switch  •  q quit •  g open github ",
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

func homeFooter() string {
	developer := developerStyle.Render("orion o_o")
	github := githubStyle.Render("github.com/orionnmm/pulse")
	pulse := pulseHighlightStyle.Render("PULSE")

	line1 := mutedStyle.Render("Developed by ") +
		developer +
		mutedStyle.Render("  •  ") +
		github

	line2 := mutedStyle.Render("Press g to visit GitHub  •  If you like ") +
		pulse +
		mutedStyle.Render(", give it a ⭐")

	return lipgloss.JoinVertical(
		lipgloss.Center,
		line1,
		line2,
	)
}

func (m Model) homePage() string {
	s := m.metrics
	// var b strings.Builder

	// PULSE logo
	logo := titleStyle.Render(systemLogo("pulse", "pulse"))

	// System overview
	overview := sectionStyle.Render("SYSTEM OVERVIEW") + "\n" +
		fmt.Sprintf("%s  %s  •  Uptime: %s",
			s.SystemInfo.Hostname,
			s.SystemInfo.Platform,
			formatUptime(s.SystemInfo.Uptime),
		)

	// Metric panels
	cpu := panel("CPU", fmt.Sprintf(
		"Usage: %.1f%%\n%s\nLoad: %.2f / %.2f / %.2f\nCores: %d logical / %d physical",
		s.CPU.UsagePercent,
		sparkline(m.cpuHistory),
		s.CPU.Load1, s.CPU.Load5, s.CPU.Load15,
		s.CPU.LogicalCores, s.CPU.PhysicalCores,
	), 40)

	memory := panel("MEMORY", fmt.Sprintf(
		"Usage: %.1f%%\n%s\nUsed: %s / Total: %s\nAvailable: %s",
		s.Memory.UsagePercent,
		sparkline(m.memoryHistory),
		bytesHuman(s.Memory.UsedBytes),
		bytesHuman(s.Memory.TotalBytes),
		bytesHuman(s.Memory.AvailableBytes),
	), 40)

	disk := panel("DISK", fmt.Sprintf(
		"Volumes: %d\nAverage capacity used: %.1f%%\n%s\nPress 4 for mountpoint details",
		len(s.Disks),
		averageDiskUsage(s.Disks),
		sparkline(m.diskHistory),
	), 40)

	network := panel("NETWORK", fmt.Sprintf(
		"Interfaces: %d\nDownload: %s/s\nUpload: %s/s\n%s",
		len(s.Networks),
		rateHuman(totalDownload(s.Networks)),
		rateHuman(totalUpload(s.Networks)),
		sparkline(m.downloadHistory),
	), 40)

	// Two-column layout
	gap := "    "

	topRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		cpu,
		gap,
		memory,
	)

	bottomRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		disk,
		gap,
		network,
	)

	grid := lipgloss.JoinVertical(
		lipgloss.Left,
		topRow,
		"",
		bottomRow,
	)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		logo,
		"",
		overview,
		"",
		grid,
		"",
		mutedStyle.Render("Choose a resource page with keys 2–6 for detailed metrics and history."),
		"",
		homeFooter(),
	)

	// Center horizontally and vertically
	contentWidth := lipgloss.Width(content)
	// contentHeight := lipgloss.Height(content)

	if m.width < contentWidth+4 {
		// Narrow terminal: stack panels vertically
		topRow = lipgloss.JoinVertical(lipgloss.Left, cpu, "", memory)
		bottomRow = lipgloss.JoinVertical(lipgloss.Left, disk, "", network)

		grid = lipgloss.JoinVertical(
			lipgloss.Left,
			topRow,
			"",
			bottomRow,
		)

		content = lipgloss.JoinVertical(
			lipgloss.Center,
			logo,
			"",
			overview,
			"",
			grid,
			"",
			mutedStyle.Render("Choose a resource page with keys 2–6 for detailed metrics and history."),
			"",
			homeFooter(),
		)

		contentWidth = lipgloss.Width(content)
		// contentHeight = lipgloss.Height(content)
	}

	// left := maxInt(0, (m.width-contentWidth)/2)
	// top := maxInt(0, (m.height-contentHeight)/2)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
		lipgloss.WithWhitespaceChars(" "),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("0")),
	)
}

func (m Model) cpuPage() string {
	c := m.metrics.CPU
	var b strings.Builder

	b.WriteString(sectionStyle.Render("CPU DETAILS"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
		keyStyle.Render("Overall Usage"), c.UsagePercent))
	b.WriteString(sparkline(m.cpuHistory))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s: %.2f%%   %s: %.2f%%   %s: %.2f%%   %s: %.2f%%\n",
		keyStyle.Render("User"), c.UserPercent,
		keyStyle.Render("System"), c.SystemPercent,
		keyStyle.Render("I/O Wait"), c.IOWaitPercent,
		keyStyle.Render("Steal"), c.StealPercent))

	b.WriteString(fmt.Sprintf("%s: %.2f / %.2f / %.2f\n",
		keyStyle.Render("Load Average"), c.Load1, c.Load5, c.Load15))

	b.WriteString(fmt.Sprintf("%s: %d   %s: %d   %s: %.0f MHz\n\n",
		keyStyle.Render("Logical Cores"), c.LogicalCores,
		keyStyle.Render("Physical Cores"), c.PhysicalCores,
		keyStyle.Render("Frequency"), c.FrequencyMHz))

	b.WriteString(sectionStyle.Render("PER-CORE USAGE"))
	b.WriteString("\n")

	for i, usage := range c.CoreUsage {
		b.WriteString(fmt.Sprintf("%s %02d  %6.2f%%  %s\n",
			keyStyle.Render("Core"), i, usage, bar(usage, 30)))
	}

	return b.String()
}

func (m Model) memoryPage() string {
	x := m.metrics.Memory
	var b strings.Builder

	b.WriteString(sectionStyle.Render("MEMORY DETAILS"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
		keyStyle.Render("RAM Usage"), x.UsagePercent))
	b.WriteString(sparkline(m.memoryHistory))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s:      %s\n",
		keyStyle.Render("Total"), bytesHuman(x.TotalBytes)))

	b.WriteString(fmt.Sprintf("%s:       %s\n",
		keyStyle.Render("Used"), bytesHuman(x.UsedBytes)))

	b.WriteString(fmt.Sprintf("%s:  %s\n",
		keyStyle.Render("Available"), bytesHuman(x.AvailableBytes)))

	b.WriteString(fmt.Sprintf("%s:       %s\n",
		keyStyle.Render("Free"), bytesHuman(x.FreeBytes)))

	b.WriteString(fmt.Sprintf("%s:     %s\n",
		keyStyle.Render("Cached"), bytesHuman(x.CachedBytes)))

	b.WriteString(fmt.Sprintf("%s:    %s\n",
		keyStyle.Render("Buffers"), bytesHuman(x.BuffersBytes)))

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("SWAP"))
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("%s: %s\n",
		keyStyle.Render("Total"), bytesHuman(x.SwapTotalBytes)))

	b.WriteString(fmt.Sprintf("%s: %s\n",
		keyStyle.Render("Used"), bytesHuman(x.SwapUsedBytes)))

	b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
		keyStyle.Render("Usage"), x.SwapPercent))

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
		marker := "  "

		line := fmt.Sprintf("%-24s %6.2f%%  %s / %s",
			truncate(d.Mountpoint, 24),
			d.UsagePercent,
			bytesHuman(d.UsedBytes),
			bytesHuman(d.TotalBytes),
		)

		if i == m.selectedDisk {
			marker = "> "
			line = selectedItemStyle.Width(m.width - 2).Render(line)
		}

		b.WriteString(marker + line + "\n")
	}

	if m.selectedDisk >= 0 && m.selectedDisk < len(m.metrics.Disks) {
		d := m.metrics.Disks[m.selectedDisk]

		b.WriteString("\n")
		b.WriteString(sectionStyle.Render("SELECTED VOLUME"))
		b.WriteString("\n")

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Device"), d.Device))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Mountpoint"), d.Mountpoint))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Filesystem"), d.Filesystem))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Total"), bytesHuman(d.TotalBytes)))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Used"), bytesHuman(d.UsedBytes)))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			keyStyle.Render("Available"), bytesHuman(d.AvailableBytes)))

		b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
			keyStyle.Render("Usage"), d.UsagePercent))

		b.WriteString(fmt.Sprintf("%s: %.2f B/s   %s: %.2f B/s\n",
			keyStyle.Render("Read"), d.ReadBytesPerSecond,
			keyStyle.Render("Write"), d.WriteBytesPerSecond))

		b.WriteString(fmt.Sprintf("%s: %.2f   %s: %.2f\n",
			keyStyle.Render("Read IOPS"), d.ReadOpsPerSecond,
			keyStyle.Render("Write IOPS"), d.WriteOpsPerSecond))
	}

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("Use ↑/↓ to select a volume."))

	return b.String()
}

func (m Model) networkPage() string {
	var b strings.Builder
	ns := m.metrics.Networks

	b.WriteString(sectionStyle.Render("NETWORK INTERFACES"))
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("%s: %s/s    %s: %s/s\n\n",
		keyStyle.Render("Total Download"), rateHuman(totalDownload(ns)),
		keyStyle.Render("Total Upload"), rateHuman(totalUpload(ns))))

	b.WriteString(fmt.Sprintf("  %-14s %-14s %-14s %s\n",
		keyStyle.Render("INTERFACE"),
		keyStyle.Render("DOWNLOAD"),
		keyStyle.Render("UPLOAD"),
		keyStyle.Render("STATUS")))

	for i, n := range ns {
		marker := "  "
		if i == m.selectedNetwork {
			marker = "> "
		}

		status := "DOWN"
		if n.IsUp {
			status = "UP"
		}

		line := fmt.Sprintf("%-14s %-14s %-14s %s",
			n.Interface,
			rateHuman(n.DownloadBytesPerSecond),
			rateHuman(n.UploadBytesPerSecond),
			status)

		if i == m.selectedNetwork {
			line = selectedItemStyle.Width(m.width - 2).Render(line)
		}

		b.WriteString(marker + line + "\n")
	}

	if m.selectedNetwork >= 0 && m.selectedNetwork < len(ns) {
		n := ns[m.selectedNetwork]

		b.WriteString("\n")
		b.WriteString(sectionStyle.Render("SELECTED INTERFACE"))
		b.WriteString("\n")

		b.WriteString(fmt.Sprintf("%s: %s   %s: %t\n",
			keyStyle.Render("Name"), n.Interface,
			keyStyle.Render("Status"), n.IsUp))

		b.WriteString(fmt.Sprintf("%s: %s   %s: %s\n",
			keyStyle.Render("Bytes Received"), bytesHuman(n.BytesReceived),
			keyStyle.Render("Bytes Sent"), bytesHuman(n.BytesSent)))

		b.WriteString(fmt.Sprintf("%s: %s/s   %s: %s/s\n",
			keyStyle.Render("Download"), rateHuman(n.DownloadBytesPerSecond),
			keyStyle.Render("Upload"), rateHuman(n.UploadBytesPerSecond)))

		b.WriteString(fmt.Sprintf("%s: %.2f   %s: %.2f\n",
			keyStyle.Render("Packets Received/s"), n.PacketsReceivedPerSecond,
			keyStyle.Render("Packets Sent/s"), n.PacketsSentPerSecond))

		b.WriteString(fmt.Sprintf("%s: %d / %d   %s: %d / %d\n",
			keyStyle.Render("Errors In/Out"), n.ErrorsIn, n.ErrorsOut,
			keyStyle.Render("Drops In/Out"), n.DropsIn, n.DropsOut))
	}

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("TRAFFIC HISTORY (AGGREGATE)"))
	b.WriteString("\n")

	b.WriteString(keyStyle.Render("Download KB/s") + "  " +
		sparkline(m.downloadHistory) + "\n")

	b.WriteString(keyStyle.Render("Upload KB/s") + "    " +
		sparkline(m.uploadHistory) + "\n")

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("Use ↑/↓ to select an interface."))

	return b.String()
}

func (m Model) systemPage() string {
	s := m.metrics.SystemInfo

	logo := systemLogo(s.OS, s.Distribution)

	logoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39")).
		Bold(true)

	logo = logoStyle.Render(logo)

	var info strings.Builder

	info.WriteString(titleStyle.Render(s.Hostname))
	info.WriteString("\n")
	info.WriteString(mutedStyle.Render(strings.Repeat("─", 30)))
	info.WriteString("\n\n")

	rows := []struct {
		key   string
		value string
	}{
		{"OS", s.OS},
		{"Platform", s.Platform},
		{"Version", s.PlatformVersion},
		{"Hostname", s.Hostname},
		{"Uptime", formatUptime(s.Uptime)},
		{"Collected", s.Timestamp.Format("2006-01-02 15:04:05")},
	}

	for _, row := range rows {
		info.WriteString(fmt.Sprintf(
			"%-12s %s\n",
			keyStyle.Render(row.key),
			row.value,
		))
	}

	info.WriteString("\n")
	info.WriteString(sectionStyle.Render("PULSE"))
	info.WriteString("\n")
	info.WriteString(fmt.Sprintf(
		"%s %s\n",
		keyStyle.Render("Version"),
		"1.0.0",
	))

	// Responsive layout
	if m.width >= 85 {
		return sectionStyle.Render("SYSTEM INFORMATION") + "\n\n" +
			lipgloss.JoinHorizontal(
				lipgloss.Top,
				logo,
				"    ",
				info.String(),
			)
	}

	return sectionStyle.Render("SYSTEM INFORMATION") + "\n\n" +
		lipgloss.JoinVertical(
			lipgloss.Left,
			logo,
			"",
			info.String(),
		)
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

//go:embed logos/*.txt
var logoFiles embed.FS

func systemLogo(osName, distro string) string {
	osName = strings.ToLower(osName)
	distro = strings.ToLower(distro)

	filename := "logos/pulse.txt"

	switch {
	case strings.Contains(osName, "darwin"),
		strings.Contains(osName, "mac"):
		filename = "logos/macos.txt"

	case distro == "ubuntu":
		filename = "logos/ubuntu.txt"

	case distro == "debian":
		filename = "logos/debian.txt"

	case distro == "arch":
		filename = "logos/arch.txt"

	case distro == "fedora":
		filename = "logos/fedora.txt"

	case distro == "kali":
		filename = "logos/kali.txt"

	case strings.Contains(osName, "windows"):
		filename = "logos/windows.txt"

	case strings.Contains(osName, "linux"):
		filename = "logos/pulse.txt"
	}

	data, err := logoFiles.ReadFile(filename)
	if err != nil {
		data, err = logoFiles.ReadFile("logos/pulse.txt")
	}

	if err != nil {
		return "PULSE"
	}

	return strings.TrimSpace(string(data))
}

// Keep the terminal model compatible with the standard Bubble Tea v1 API.
var _ tea.Model = Model{}
