package server

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/orionnmm/pulse/internal/provider"
)

type Page int

var tabNames = []string{"Home", "CPU", "Memory", "Disk", "Network", "System"}

const (
	PageHome Page = iota
	PageCPU
	PageMemory
	PageDisk
	PageNetwork
	PageSystem
)

type Model struct {
	provider provider.MetricsProvider
	Metrics  *metrics.SystemMetrics
	err      error

	loading     bool
	width       int
	height      int
	lastUpdated time.Time
	page        Page
	scroll      int

	selectedNetwork   int
	networkListOffset int
	selectedDisk      int
	diskListOffset    int

	cpuHistory        []float64
	cpuBreakdown      []cpuBreakdownSample
	memoryHistory     []float64
	downloadHistory   []float64
	uploadHistory     []float64
	diskHistory       []float64
	networkHistory    map[string]networkRateHistory
	diskDeviceHistory map[string]diskRateHistory
}

type cpuBreakdownSample struct {
	user, system, iowait, steal float64
}

type networkRateHistory struct {
	download, upload []float64
}

type diskRateHistory struct {
	read, write []float64
}

func NewModel(p provider.MetricsProvider) Model {
	return Model{
		provider: p,
		loading:  true,
		page:     PageHome,
	}
}

func (m Model) Init() tea.Cmd {
	return fetchMetrics(m.provider)
}
