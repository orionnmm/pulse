package server

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/NimbleMarkets/ntcharts/canvas"
	"github.com/NimbleMarkets/ntcharts/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/linechart"
	"github.com/NimbleMarkets/ntcharts/linechart/streamlinechart"
	"github.com/charmbracelet/lipgloss"
	"github.com/orionnmm/pulse/internal/metrics"
	logo "github.com/orionnmm/pulse/internal/tui/components"
	styl "github.com/orionnmm/pulse/internal/tui/styles"
)

func (m Model) View() string {
	var b strings.Builder

	// b.WriteString(styl.TitleStyle.Render("PULSE"))
	// b.WriteString("  ")
	// b.WriteString(styl.SubtitleStyle.Render("System Observability"))
	// if m.Metrics != nil {
	// 	b.WriteString("  ")
	// 	b.WriteString(styl.MutedStyle.Render(m.Metrics.SystemInfo.Hostname))
	// }
	// b.WriteString("\n")

	for i, name := range tabNames {
		if Page(i) == m.page {
			b.WriteString(styl.ActiveTabStyle.Render(fmt.Sprintf("%d %s", i+1, name)))
		} else {
			b.WriteString(styl.TabStyle.Render(fmt.Sprintf("%d %s", i+1, name)))
		}
	}
	b.WriteString("\n")
	b.WriteString(styl.BarStyle.Render(strings.Repeat("─", maxInt(20, m.width))))
	b.WriteString("\n")

	body := m.renderPage()
	lines := strings.Split(body, "\n")
	available := m.height - 8
	if m.err != nil {
		available -= 1
	}
	if m.height <= 0 {
		available = 16
	}
	if available < 1 {
		available = 1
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

	b.WriteString("\n\n")
	// b.WriteString(strings.Repeat("─", maxInt(20, m.width)))
	// if m.lastUpdated.IsZero() {
	// 	b.WriteString("\n")
	// 	b.WriteString(styl.BarStyle.Render("Collecting metrics..."))
	// } else {
	// 	b.WriteString("\n")
	// 	b.WriteString(styl.BarStyle.Render(fmt.Sprintf(
	// 		"Updated %s  •  ↑↓ scroll/select  •  1-6 pages  •  Tab switch  •  q quit •  g open github ",
	// 		m.lastUpdated.Format("15:04:05"),
	// 	)))
	// }
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(styl.WarningStyle.Render("Some collectors reported errors: " + m.err.Error()))
	}
	return b.String()
}

func (m Model) renderPage() string {
	if m.loading && m.Metrics == nil {
		return "Collecting system metrics..."
	}
	if m.Metrics == nil {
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
	developer := styl.DeveloperStyle.Render("orion o_o")
	github := styl.GithubStyle.Render("github.com/orionnmm/pulse")
	pulse := styl.PulseHighlightStyle.Render("PULSE")

	line1 := styl.MutedStyle.Render("Developed by ") +
		developer +
		styl.MutedStyle.Render("  •  ") +
		github

	line2 := styl.MutedStyle.Render("Press g to visit GitHub  •  If you like ") +
		pulse +
		styl.MutedStyle.Render(", give it a ⭐")

	return lipgloss.JoinVertical(
		lipgloss.Center,
		line1,
		line2,
	)
}

func (m Model) homePage() string {
	s := m.Metrics
	// var b strings.Builder

	// PULSE logo
	logo := styl.TitleStyle.Render(logo.SystemLogo("pulse", "pulse"))

	// System overview
	overview := styl.SectionStyle.Render("SYSTEM OVERVIEW") + "\n" +
		fmt.Sprintf("%s  %s  •  Uptime: %s",
			s.SystemInfo.Hostname,
			s.SystemInfo.Platform,
			formatUptime(s.SystemInfo.Uptime),
		)

	// Metric panels
	cpu := panel("CPU", fmt.Sprintf(
		"Usage: %.1f%%\nLoad: %.2f / %.2f / %.2f\nCores: %d logical / %d physical",
		s.CPU.UsagePercent,
		// sparkline(m.cpuHistory),
		s.CPU.Load1, s.CPU.Load5, s.CPU.Load15,
		s.CPU.LogicalCores, s.CPU.PhysicalCores,
	), 40)

	memory := panel("MEMORY", fmt.Sprintf(
		"Usage: %.1f%%\nUsed: %s / Total: %s\nAvailable: %s",
		s.Memory.UsagePercent,
		// sparkline(m.memoryHistory),
		bytesHuman(s.Memory.UsedBytes),
		bytesHuman(s.Memory.TotalBytes),
		bytesHuman(s.Memory.AvailableBytes),
	), 40)

	disk := panel("DISK", fmt.Sprintf(
		"Volumes: %d\nAverage capacity used: %.1f%%\nPress 4 for mountpoint details",
		len(s.Disks),
		averageDiskUsage(s.Disks),
		// sparkline(m.diskHistory),
	), 40)

	network := panel("NETWORK", fmt.Sprintf(
		"Interfaces: %d\nDownload: %s/s\nUpload: %s/s",
		len(s.Networks),
		rateHuman(totalDownload(s.Networks)),
		rateHuman(totalUpload(s.Networks)),
		// sparkline(m.downloadHistory),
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
		styl.MutedStyle.Render("Choose a resource page with keys 2–6 for detailed metrics and history."),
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
			styl.MutedStyle.Render("Choose a resource page with keys 2–6 for detailed metrics and history."),
			"",
			homeFooter(),
		)

		contentWidth = lipgloss.Width(content)
		// contentHeight = lipgloss.Height(content)
	}

	// left := maxInt(0, (m.width-contentWidth)/2)
	// top := maxInt(0, (m.height-contentHeight)/2)
	availableHeight := maxInt(5, m.height-6)
	return lipgloss.Place(
		m.width,
		availableHeight, //m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
		lipgloss.WithWhitespaceChars(" "),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("0")),
	)
}

func (m Model) cpuPage() string {
	c := m.Metrics.CPU
	var b strings.Builder

	b.WriteString(styl.SectionStyle.Render("CPU USAGE · LAST 60 SAMPLES"))
	b.WriteString(fmt.Sprintf("   %s %.1f%%   %s %.2f / %.2f / %.2f\n",
		styl.KeyStyle.Render("Now"), c.UsagePercent,
		styl.KeyStyle.Render("Load 1/5/15m"), c.Load1, c.Load5, c.Load15))
	b.WriteString(cpuUsageChart(m.cpuHistory, m.width))
	b.WriteString("\n")

	b.WriteString(styl.SectionStyle.Render("CPU TIME SPLIT"))
	b.WriteString("\n")
	b.WriteString(cpuBreakdownChart(m.cpuBreakdown, m.width))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Render(fmt.Sprintf("User %.0f%%", c.UserPercent)) + "  " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(fmt.Sprintf("System %.0f%%", c.SystemPercent)) + "  " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render(fmt.Sprintf("I/O wait %.0f%%", c.IOWaitPercent)) + "  " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Render(fmt.Sprintf("Steal %.0f%%", c.StealPercent)) + "\n\n")

	b.WriteString(fmt.Sprintf("%s %d logical / %d physical   %s %.0f MHz\n\n",
		styl.KeyStyle.Render("CPU"), c.LogicalCores, c.PhysicalCores,
		styl.KeyStyle.Render("Frequency"), c.FrequencyMHz))

	b.WriteString(styl.SectionStyle.Render("PER-CORE USAGE"))
	b.WriteString("\n")
	b.WriteString(coreUsageChart(c.CoreUsage, m.width))

	return b.String()
}

func cpuUsageChart(history []float64, terminalWidth int) string {
	width := minInt(76, maxInt(30, terminalWidth-4))
	maxX := float64(len(history) - 1)
	if maxX < 1 {
		maxX = 1
	}
	color := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	chart := linechart.New(width, 8, 0, maxX, 0, 100,
		linechart.WithXYSteps(0, 2),
		linechart.WithStyles(lipgloss.NewStyle().Foreground(lipgloss.Color("240")), styl.MutedStyle, color),
	)
	for i := 1; i < len(history); i++ {
		chart.DrawBrailleLineWithStyle(
			canvas.Float64Point{X: float64(i - 1), Y: history[i-1]},
			canvas.Float64Point{X: float64(i), Y: history[i]},
			color,
		)
	}
	chart.DrawXYAxisAndLabel()
	return chart.View()
}

func utilizationChart(history []float64, width int, color string) streamlinechart.Model {
	chart := streamlinechart.New(width, 9,
		streamlinechart.WithYRange(0, 100),
		streamlinechart.WithStyles(runes.ArcLineStyle, lipgloss.NewStyle().Foreground(lipgloss.Color(color))),
	)
	for _, usage := range history {
		chart.Push(usage)
	}
	return chart
}

func dualRateChart(first, second []float64, width, height int, firstName, secondName, firstColor, secondColor string) string {
	chart := streamlinechart.New(width, height)
	chart.SetDataSetStyles(firstName, runes.ArcLineStyle, lipgloss.NewStyle().Foreground(lipgloss.Color(firstColor)))
	chart.SetDataSetStyles(secondName, runes.ArcLineStyle, lipgloss.NewStyle().Foreground(lipgloss.Color(secondColor)))
	for _, value := range first {
		chart.PushDataSet(firstName, value)
	}
	for _, value := range second {
		chart.PushDataSet(secondName, value)
	}
	chart.DrawAll()
	return chart.View()
}

func cpuBreakdownChart(history []cpuBreakdownSample, terminalWidth int) string {
	width := minInt(60, maxInt(30, terminalWidth-4))
	chart := barchart.New(width, 3,
		barchart.WithHorizontalBars(),
		barchart.WithNoAxis(),
		barchart.WithNoAutoMaxValue(),
		barchart.WithMaxValue(100),
		barchart.WithBarWidth(1),
		barchart.WithBarGap(0),
	)
	colors := []string{"42", "39", "214", "201"}
	var sample cpuBreakdownSample
	if len(history) > 0 {
		sample = history[len(history)-1]
	}
	chart.Push(barchart.BarData{Values: []barchart.BarValue{
		{Name: "User", Value: sample.user, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(colors[0]))},
		{Name: "System", Value: sample.system, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(colors[1]))},
		{Name: "I/O wait", Value: sample.iowait, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(colors[2]))},
		{Name: "Steal", Value: sample.steal, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(colors[3]))},
	}})
	chart.Draw()
	return chart.View()
}

func coreUsageChart(values []float64, terminalWidth int) string {
	if len(values) == 0 {
		return "No per-core data available."
	}
	chart := barchart.New(minInt(76, maxInt(30, terminalWidth-4)), len(values)+2,
		barchart.WithHorizontalBars(),
		barchart.WithNoAutoMaxValue(),
		barchart.WithMaxValue(100),
		barchart.WithBarWidth(1),
	)
	for i, value := range values {
		color := "46"
		if value >= 80 {
			color = "196"
		} else if value >= 60 {
			color = "214"
		}
		chart.Push(barchart.BarData{
			Label:  fmt.Sprintf("Core %02d  %5.1f%%", i, value),
			Values: []barchart.BarValue{{Value: value, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(color))}},
		})
	}
	chart.Draw()
	return chart.View()
}

func memoryCompositionChart(usedPercent float64, total, available uint64, terminalWidth int) string {
	availablePercent := 100 - usedPercent
	if total > 0 && available <= total {
		availablePercent = float64(available) / float64(total) * 100
	}
	chart := barchart.New(maxInt(30, terminalWidth-4), 3,
		barchart.WithHorizontalBars(),
		barchart.WithNoAxis(),
		barchart.WithNoAutoMaxValue(),
		barchart.WithMaxValue(100),
		barchart.WithBarWidth(1),
	)
	chart.Push(barchart.BarData{Label: "RAM", Values: []barchart.BarValue{
		{Name: "Used", Value: usedPercent, Style: lipgloss.NewStyle().Foreground(lipgloss.Color("39"))},
		{Name: "Available", Value: availablePercent, Style: lipgloss.NewStyle().Foreground(lipgloss.Color("240"))},
	}})
	chart.Draw()
	return chart.View()
}

func diskUsageChart(disks []metrics.Disk, selected, terminalWidth int) string {
	chart := barchart.New(maxInt(30, terminalWidth-4), maxInt(4, len(disks)+2),
		barchart.WithHorizontalBars(),
		barchart.WithNoAutoMaxValue(),
		barchart.WithMaxValue(100),
		barchart.WithBarWidth(1),
	)
	for i, disk := range disks {
		color := []string{"39", "46", "214", "201"}[i%4]
		if i == selected {
			color = "226"
		}
		chart.Push(barchart.BarData{
			Label:  truncate(disk.Mountpoint, 18),
			Values: []barchart.BarValue{{Value: disk.UsagePercent, Style: lipgloss.NewStyle().Foreground(lipgloss.Color(color))}},
		})
	}
	chart.Draw()
	return chart.View()
}

func (m Model) memoryPage() string {
	x := m.Metrics.Memory
	var b strings.Builder

	b.WriteString(styl.SectionStyle.Render("MEMORY UTILIZATION"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
		styl.KeyStyle.Render("RAM Usage"), x.UsagePercent))
	b.WriteString(utilizationChart(m.memoryHistory, maxInt(30, m.width-4), "39").View())
	b.WriteString("\n")
	b.WriteString(memoryCompositionChart(x.UsagePercent, x.TotalBytes, x.AvailableBytes, m.width))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("%s:      %s\n",
		styl.KeyStyle.Render("Total"), bytesHuman(x.TotalBytes)))

	b.WriteString(fmt.Sprintf("%s:       %s\n",
		styl.KeyStyle.Render("Used"), bytesHuman(x.UsedBytes)))

	b.WriteString(fmt.Sprintf("%s:  %s\n",
		styl.KeyStyle.Render("Available"), bytesHuman(x.AvailableBytes)))

	b.WriteString(fmt.Sprintf("%s:       %s\n",
		styl.KeyStyle.Render("Free"), bytesHuman(x.FreeBytes)))

	b.WriteString(fmt.Sprintf("%s:     %s\n",
		styl.KeyStyle.Render("Cached"), bytesHuman(x.CachedBytes)))

	b.WriteString(fmt.Sprintf("%s:    %s\n",
		styl.KeyStyle.Render("Buffers"), bytesHuman(x.BuffersBytes)))

	b.WriteString("\n")
	b.WriteString(styl.SectionStyle.Render("SWAP"))
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("%s: %s\n",
		styl.KeyStyle.Render("Total"), bytesHuman(x.SwapTotalBytes)))

	b.WriteString(fmt.Sprintf("%s: %s\n",
		styl.KeyStyle.Render("Used"), bytesHuman(x.SwapUsedBytes)))

	b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
		styl.KeyStyle.Render("Usage"), x.SwapPercent))

	return b.String()
}

func (m Model) diskPage() string {
	var b strings.Builder
	b.WriteString(styl.SectionStyle.Render("DISK ACTIVITY · LAST 60 SAMPLES"))
	b.WriteString("\n")
	b.WriteString(dualRateChart(m.diskReadHistory, m.diskWriteHistory, maxInt(30, m.width-4), 8, "Read", "Write", "39", "214"))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render("Read MB/s") + "   " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("Write MB/s"))
	b.WriteString("\n\n")
	b.WriteString(styl.SectionStyle.Render("VOLUME UTILIZATION"))
	b.WriteString("\n")

	if len(m.Metrics.Disks) == 0 {
		return b.String() + "No disk metrics available."
	}

	b.WriteString(diskUsageChart(m.Metrics.Disks, m.selectedDisk, m.width))

	if m.selectedDisk >= 0 && m.selectedDisk < len(m.Metrics.Disks) {
		d := m.Metrics.Disks[m.selectedDisk]

		b.WriteString("\n")
		b.WriteString(styl.SectionStyle.Render("SELECTED VOLUME"))
		b.WriteString("\n")

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Device"), d.Device))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Mountpoint"), d.Mountpoint))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Filesystem"), d.Filesystem))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Total"), bytesHuman(d.TotalBytes)))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Used"), bytesHuman(d.UsedBytes)))

		b.WriteString(fmt.Sprintf("%s: %s\n",
			styl.KeyStyle.Render("Available"), bytesHuman(d.AvailableBytes)))

		b.WriteString(fmt.Sprintf("%s: %.2f%%\n",
			styl.KeyStyle.Render("Usage"), d.UsagePercent))

		b.WriteString(fmt.Sprintf("%s: %.2f B/s   %s: %.2f B/s\n",
			styl.KeyStyle.Render("Read"), d.ReadBytesPerSecond,
			styl.KeyStyle.Render("Write"), d.WriteBytesPerSecond))

		b.WriteString(fmt.Sprintf("%s: %.2f   %s: %.2f\n",
			styl.KeyStyle.Render("Read IOPS"), d.ReadOpsPerSecond,
			styl.KeyStyle.Render("Write IOPS"), d.WriteOpsPerSecond))
	}

	b.WriteString("\n")
	b.WriteString(styl.MutedStyle.Render("Use ↑/↓ to select a volume."))

	return b.String()
}

func (m Model) networkPage() string {
	ns := m.Metrics.Networks
	var summary strings.Builder
	summary.WriteString(styl.SectionStyle.Render("NETWORK INTERFACES"))
	summary.WriteString("\n")
	summary.WriteString(fmt.Sprintf("Total ↓ %s/s     Total ↑ %s/s\n\n",
		rateHuman(totalDownload(ns)), rateHuman(totalUpload(ns))))
	if len(ns) == 0 {
		return summary.String() + "No network interfaces available."
	}

	selected := m.selectedNetwork
	if selected < 0 || selected >= len(ns) {
		selected = 0
	}
	network := ns[selected]
	history := m.networkHistory[network.Interface]
	leftWidth := maxInt(24, m.width/3-2)
	rightWidth := maxInt(34, m.width-leftWidth-8)
	list := networkInterfaceList(ns, selected, m.networkListOffset, networkListCapacity(m.height), leftWidth-4)
	detail := networkSelectedPanel(network, history, rightWidth-4)

	if m.width >= 100 {
		panels := lipgloss.JoinHorizontal(lipgloss.Top,
			styl.PanelStyle.Width(leftWidth).Render(list),
			styl.PanelStyle.Width(rightWidth).Render(detail),
		)
		summary.WriteString(panels)
	} else {
		summary.WriteString(styl.PanelStyle.Width(maxInt(24, m.width-4)).Render(list))
		summary.WriteString("\n")
		summary.WriteString(styl.PanelStyle.Width(maxInt(24, m.width-4)).Render(detail))
	}
	summary.WriteString("\n\n")
	summary.WriteString(styl.MutedStyle.Render("Use ↑/↓ to select an interface."))
	return summary.String()
}

func networkInterfaceList(interfaces []metrics.Network, selected, offset, capacity, width int) string {
	var b strings.Builder
	b.WriteString(styl.SectionStyle.Render("INTERFACE  ↓ RX / ↑ TX"))
	b.WriteString("\n\n")
	start := minInt(maxInt(0, offset), maxInt(0, len(interfaces)-capacity))
	end := minInt(len(interfaces), start+capacity)
	if start > 0 {
		b.WriteString(styl.MutedStyle.Render(fmt.Sprintf("↑ %d more", start)))
		b.WriteString("\n")
	}
	for i := start; i < end; i++ {
		n := interfaces[i]
		status := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("DOWN")
		if n.IsUp {
			status = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true).Render("UP")
		}
		row := fmt.Sprintf("%-12s %s\n↓ %-10s  ↑ %s",
			truncate(n.Interface, 12), status,
			rateHuman(n.DownloadBytesPerSecond), rateHuman(n.UploadBytesPerSecond))
		style := lipgloss.NewStyle().Width(maxInt(12, width)).Padding(0, 1)
		if i == selected {
			style = styl.SelectedItemStyle.Width(maxInt(12, width))
		}
		b.WriteString(style.Render(row))
		if i+1 < end {
			b.WriteString("\n\n")
		}
	}
	if end < len(interfaces) {
		b.WriteString("\n")
		b.WriteString(styl.MutedStyle.Render(fmt.Sprintf("↓ %d more", len(interfaces)-end)))
	}
	return b.String()
}

func networkSelectedPanel(n metrics.Network, history networkRateHistory, width int) string {
	var b strings.Builder
	b.WriteString(styl.SectionStyle.Render("SELECTED INTERFACE"))
	b.WriteString("\n")
	status := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true).Render("DOWN")
	if n.IsUp {
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true).Render("UP")
	}
	b.WriteString(fmt.Sprintf("%s  %s\n\n", styl.TitleStyle.Render(n.Interface), status))
	b.WriteString(styl.MutedStyle.Render("THROUGHPUT · LAST 60 SAMPLES"))
	b.WriteString("\n")
	b.WriteString(dualRateChart(history.download, history.upload, maxInt(30, width), 9, "Download", "Upload", "46", "201"))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Render("↓ Download  ") +
		lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Render("↑ Upload") + "  " + styl.MutedStyle.Render("KB/s"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("↓ %s/s    ↑ %s/s\n",
		rateHuman(n.DownloadBytesPerSecond), rateHuman(n.UploadBytesPerSecond)))
	b.WriteString(fmt.Sprintf("Received %s    Sent %s\n",
		bytesHuman(n.BytesReceived), bytesHuman(n.BytesSent)))
	b.WriteString(fmt.Sprintf("Packets/s  ↓ %.1f    ↑ %.1f\n",
		n.PacketsReceivedPerSecond, n.PacketsSentPerSecond))
	b.WriteString(fmt.Sprintf("Errors  ↓ %d   ↑ %d\nDrops  ↓ %d   ↑ %d",
		n.ErrorsIn, n.ErrorsOut, n.DropsIn, n.DropsOut))
	return b.String()
}

func (m Model) systemPage() string {
	s := m.Metrics.SystemInfo

	logo := logo.SystemLogo(s.OS, s.Distribution)

	logoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39")).
		Bold(true)

	logo = logoStyle.Render(logo)

	var info strings.Builder

	info.WriteString(styl.TitleStyle.Render(s.Hostname))
	info.WriteString("\n")
	info.WriteString(styl.MutedStyle.Render(strings.Repeat("─", 30)))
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
			styl.KeyStyle.Render(row.key),
			row.value,
		))
	}

	info.WriteString("\n")
	info.WriteString(styl.SectionStyle.Render("PULSE"))
	info.WriteString("\n")
	info.WriteString(fmt.Sprintf(
		"%s %s\n",
		styl.KeyStyle.Render("Version"),
		"1.0.0",
	))

	// Responsive layout
	if m.width >= 85 {
		return styl.SectionStyle.Render("SYSTEM INFORMATION") + "\n\n" +
			lipgloss.JoinHorizontal(
				lipgloss.Top,
				logo,
				"    ",
				info.String(),
			)
	}

	return styl.SectionStyle.Render("SYSTEM INFORMATION") + "\n\n" +
		lipgloss.JoinVertical(
			lipgloss.Left,
			logo,
			"",
			info.String(),
		)
}

func panel(title, body string, width int) string {
	content := styl.SectionStyle.Render(title) + "\n" + body
	return styl.PanelStyle.Width(width).Render(content)
}

func sparkline(values []float64) string {
	if len(values) == 0 {
		return styl.MutedStyle.Render("waiting for history...")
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Keep the terminal model compatible with the standard Bubble Tea v1 API.
