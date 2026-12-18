package server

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

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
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
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "2":
			m.page = PageCPU
			m.scroll = 0
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "3":
			m.page = PageMemory
			m.scroll = 0
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "4":
			m.page = PageDisk
			m.scroll = 0
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "5":
			m.page = PageNetwork
			m.scroll = 0
			m.networkListOffset = 0
		case "6":
			m.page = PageSystem
			m.scroll = 0
			m.networkListOffset = 0
		case "tab", "right":
			m.page = Page((int(m.page) + 1) % len(tabNames))
			m.scroll = 0
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "shift+tab", "left":
			m.page = Page((int(m.page) + len(tabNames) - 1) % len(tabNames))
			m.scroll = 0
			m.networkListOffset = 0
			m.diskListOffset = 0
		case "up", "k":
			if m.page == PageNetwork {
				if m.selectedNetwork > 0 {
					m.selectedNetwork--
					if m.selectedNetwork < m.networkListOffset {
						m.networkListOffset = m.selectedNetwork
					}
				}
			} else if m.page == PageDisk {
				if m.selectedDisk > 0 {
					m.selectedDisk--
					if m.selectedDisk < m.diskListOffset {
						m.diskListOffset = m.selectedDisk
					}
				}
			} else if m.scroll > 0 {
				m.scroll--
			}
		case "down", "j":
			if m.page == PageNetwork && m.Metrics != nil {
				if m.selectedNetwork < len(m.Metrics.Networks)-1 {
					m.selectedNetwork++
					if m.selectedNetwork >= m.networkListOffset+networkListCapacity(m.height) {
						m.networkListOffset = m.selectedNetwork - networkListCapacity(m.height) + 1
					}
				}
			} else if m.page == PageDisk && m.Metrics != nil {
				if m.selectedDisk < len(m.Metrics.Disks)-1 {
					m.selectedDisk++
					if m.selectedDisk >= m.diskListOffset+networkListCapacity(m.height) {
						m.diskListOffset = m.selectedDisk - networkListCapacity(m.height) + 1
					}
				}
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
		if m.page == PageNetwork && m.Metrics != nil && len(m.Metrics.Networks) > 0 {
			capacity := networkListCapacity(m.height)
			m.networkListOffset = m.selectedNetwork
			maxOffset := maxInt(0, len(m.Metrics.Networks)-capacity)
			if m.networkListOffset > maxOffset {
				m.networkListOffset = maxOffset
			}
		}
		if m.page == PageDisk && m.Metrics != nil && len(m.Metrics.Disks) > 0 {
			capacity := networkListCapacity(m.height)
			m.diskListOffset = m.selectedDisk
			maxOffset := maxInt(0, len(m.Metrics.Disks)-capacity)
			if m.diskListOffset > maxOffset {
				m.diskListOffset = maxOffset
			}
		}

	case metricsMsg:
		m.Metrics = msg.metrics
		m.err = msg.err
		m.loading = false
		if msg.metrics != nil {
			m.lastUpdated = time.Now()
			m.addHistory(msg.metrics)
			if len(msg.metrics.Networks) == 0 {
				m.selectedNetwork = 0
				m.networkListOffset = 0
			} else {
				if m.selectedNetwork >= len(msg.metrics.Networks) {
					m.selectedNetwork = len(msg.metrics.Networks) - 1
				}
				capacity := networkListCapacity(m.height)
				if m.selectedNetwork < m.networkListOffset {
					m.networkListOffset = m.selectedNetwork
				} else if m.selectedNetwork >= m.networkListOffset+capacity {
					m.networkListOffset = m.selectedNetwork - capacity + 1
				}
			}
			if len(msg.metrics.Disks) == 0 {
				m.selectedDisk = 0
				m.diskListOffset = 0
			} else {
				if m.selectedDisk >= len(msg.metrics.Disks) {
					m.selectedDisk = len(msg.metrics.Disks) - 1
				}
				capacity := networkListCapacity(m.height)
				if m.selectedDisk < m.diskListOffset {
					m.diskListOffset = m.selectedDisk
				} else if m.selectedDisk >= m.diskListOffset+capacity {
					m.diskListOffset = m.selectedDisk - capacity + 1
				}
			}
		}
		return m, tick()

	case tickMsg:
		return m, fetchMetrics(m.provider)
	}

	return m, nil
}

func networkListCapacity(height int) int {
	if height <= 0 {
		height = 24
	}
	return maxInt(1, (height-18)/4)
}

func (m *Model) addHistory(s *metrics.SystemMetrics) {
	m.cpuHistory = appendSample(m.cpuHistory, s.CPU.UsagePercent)
	m.cpuBreakdown = append(m.cpuBreakdown, cpuBreakdownSample{
		user: s.CPU.UserPercent, system: s.CPU.SystemPercent,
		iowait: s.CPU.IOWaitPercent, steal: s.CPU.StealPercent,
	})
	if len(m.cpuBreakdown) > 60 {
		m.cpuBreakdown = append([]cpuBreakdownSample(nil), m.cpuBreakdown[len(m.cpuBreakdown)-60:]...)
	}
	m.memoryHistory = appendSample(m.memoryHistory, s.Memory.UsagePercent)

	var down, up float64
	interfaceHistory := make(map[string]networkRateHistory, len(s.Networks))
	for _, n := range s.Networks {
		down += n.DownloadBytesPerSecond
		up += n.UploadBytesPerSecond
		history := m.networkHistory[n.Interface]
		history.download = appendSample(history.download, n.DownloadBytesPerSecond/1024)
		history.upload = appendSample(history.upload, n.UploadBytesPerSecond/1024)
		interfaceHistory[n.Interface] = history
	}
	m.networkHistory = interfaceHistory
	m.downloadHistory = appendSample(m.downloadHistory, down/1024)
	m.uploadHistory = appendSample(m.uploadHistory, up/1024)

	var diskUsage float64
	deviceHistory := make(map[string]diskRateHistory, len(s.Disks))
	if len(s.Disks) > 0 {
		for _, d := range s.Disks {
			diskUsage += d.UsagePercent
			key := diskHistoryKey(d)
			history := m.diskDeviceHistory[key]
			history.read = appendSample(history.read, d.ReadBytesPerSecond/(1024*1024))
			history.write = appendSample(history.write, d.WriteBytesPerSecond/(1024*1024))
			deviceHistory[key] = history
		}
		diskUsage /= float64(len(s.Disks))
	}
	m.diskDeviceHistory = deviceHistory
	m.diskHistory = appendSample(m.diskHistory, diskUsage)
}

func diskHistoryKey(d metrics.Disk) string {
	if d.Device != "" {
		return d.Device
	}
	return d.Mountpoint
}

func appendSample(values []float64, value float64) []float64 {
	const limit = 60
	values = append(values, value)
	if len(values) > limit {
		values = append([]float64(nil), values[len(values)-limit:]...)
	}
	return values
}
