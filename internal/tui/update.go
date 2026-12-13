package tui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/orionnmm/pulse/internal/provider"
	"github.com/pkg/browser"
)

type metricsMsg struct {
	metrics *metrics.SystemMetrics
	err     error
}

type tickMsg time.Time

func fetchMetrics(p provider.MetricsProvider) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		result, err := p.Collect(ctx)
		return metricsMsg{metrics: result, err: err}
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "g":
			_ = browser.OpenURL("https://github.com/orionnmm/pulse")
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.page = PageHome
			m.scroll = 0
		case "2":
			m.page = PageCPU
			m.scroll = 0
		case "3":
			m.page = PageMemory
			m.scroll = 0
		case "4":
			m.page = PageDisk
			m.scroll = 0
		case "5":
			m.page = PageNetwork
			m.scroll = 0
		case "6":
			m.page = PageSystem
			m.scroll = 0
		case "tab", "right":
			m.page = Page((int(m.page) + 1) % len(pageNames))
			m.scroll = 0
		case "shift+tab", "left":
			m.page = Page((int(m.page) + len(pageNames) - 1) % len(pageNames))
			m.scroll = 0
		case "up", "k":
			if m.page == PageNetwork && m.selectedNetwork > 0 {
				m.selectedNetwork--
			} else if m.page == PageDisk && m.selectedDisk > 0 {
				m.selectedDisk--
			} else if m.scroll > 0 {
				m.scroll--
			}
		case "down", "j":
			if m.page == PageNetwork && m.metrics != nil && m.selectedNetwork < len(m.metrics.Networks)-1 {
				m.selectedNetwork++
			} else if m.page == PageDisk && m.metrics != nil && m.selectedDisk < len(m.metrics.Disks)-1 {
				m.selectedDisk++
			} else {
				m.scroll++
			}
		case "pgup":
			m.scroll -= 10
			if m.scroll < 0 {
				m.scroll = 0
			}
		case "pgdown":
			m.scroll += 10
		case "home":
			m.scroll = 0
		case "end":
			m.scroll = 1 << 20
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case metricsMsg:
		m.metrics = msg.metrics
		m.err = msg.err
		m.loading = false
		if msg.metrics != nil {
			m.lastUpdated = time.Now()
			m.addHistory(msg.metrics)
		}
		return m, tick()

	case tickMsg:
		return m, fetchMetrics(m.provider)
	}

	return m, nil
}

func (m *Model) addHistory(s *metrics.SystemMetrics) {
	m.cpuHistory = appendSample(m.cpuHistory, s.CPU.UsagePercent)
	m.memoryHistory = appendSample(m.memoryHistory, s.Memory.UsagePercent)

	var down, up float64
	for _, n := range s.Networks {
		down += n.DownloadBytesPerSecond
		up += n.UploadBytesPerSecond
	}
	m.downloadHistory = appendSample(m.downloadHistory, down/1024)
	m.uploadHistory = appendSample(m.uploadHistory, up/1024)

	var diskUsage float64
	if len(s.Disks) > 0 {
		for _, d := range s.Disks {
			diskUsage += d.UsagePercent
		}
		diskUsage /= float64(len(s.Disks))
	}
	m.diskHistory = appendSample(m.diskHistory, diskUsage)
}

func appendSample(values []float64, value float64) []float64 {
	const limit = 60
	values = append(values, value)
	if len(values) > limit {
		values = append([]float64(nil), values[len(values)-limit:]...)
	}
	return values
}
