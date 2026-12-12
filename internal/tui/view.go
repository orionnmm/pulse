package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D5FFF"))

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00D7AF"))

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))
)

func (m Model) renderContent() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("PULSE"))
	b.WriteString("  ")
	b.WriteString(mutedStyle.Render("System Observability"))
	b.WriteString("\n\n")

	if m.loading {
		b.WriteString("Collecting system metrics...")
		return b.String()
	}

	if m.metrics == nil {
		b.WriteString("No metrics available.")
		if m.err != nil {
			b.WriteString("\n")
			b.WriteString(m.err.Error())
		}
		return b.String()
	}

	s := m.metrics

	b.WriteString(sectionStyle.Render("SYSTEM"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Hostname: %s\n", s.SystemInfo.Hostname))
	b.WriteString(fmt.Sprintf("OS:       %s\n", s.SystemInfo.OS))
	b.WriteString(fmt.Sprintf("Platform: %s\n", s.SystemInfo.Platform))
	b.WriteString(fmt.Sprintf("Uptime:   %d seconds\n", s.SystemInfo.Uptime))

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("CPU"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(
		"Usage: %s\n",
		valueStyle.Render(fmt.Sprintf("%.2f%%", s.CPU.UsagePercent)),
	))
	b.WriteString(fmt.Sprintf("Cores: %d logical / %d physical\n",
		s.CPU.LogicalCores,
		s.CPU.PhysicalCores,
	))
	b.WriteString(fmt.Sprintf("Load:  %.2f / %.2f / %.2f\n",
		s.CPU.Load1,
		s.CPU.Load5,
		s.CPU.Load15,
	))

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("MEMORY"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Usage: %.2f%%\n", s.Memory.UsagePercent))
	b.WriteString(fmt.Sprintf("Total: %d MiB\n", s.Memory.TotalBytes/1024/1024))
	b.WriteString(fmt.Sprintf("Used:  %d MiB\n", s.Memory.UsedBytes/1024/1024))
	b.WriteString(fmt.Sprintf("Free:  %d MiB\n", s.Memory.FreeBytes/1024/1024))

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("DISKS"))
	b.WriteString("\n")

	for _, disk := range s.Disks {
		b.WriteString(fmt.Sprintf(
			"%s  %.2f%% used  (%s)\n",
			disk.Mountpoint,
			disk.UsagePercent,
			disk.Device,
		))
	}

	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("NETWORK"))
	b.WriteString("\n")

	for _, network := range s.Networks {
		b.WriteString(fmt.Sprintf(
			"%s  ↓ %.2f KB/s  ↑ %.2f KB/s\n",
			network.Interface,
			network.DownloadBytesPerSecond/1024,
			network.UploadBytesPerSecond/1024,
		))
	}

	b.WriteString("\n")

	if m.err != nil {
		b.WriteString(lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFAA00")).
			Render("Warning: Some metrics could not be collected."))
		b.WriteString("\n")
	}

	b.WriteString(mutedStyle.Render(
		fmt.Sprintf("Last updated: %s", m.lastUpdated.Format("15:04:05")),
	))

	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render("Press q to quit"))

	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render(
		"↑/↓ scroll • PgUp/PgDown page • q quit",
	))
	return b.String()
}

func (m Model) View() tea.View {
	return tea.View{
		Content: m.viewport.View(),
	}

}
