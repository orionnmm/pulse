package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/orionnmm/pulse/internal/provider"
)

type Page int

const (
	PageHome Page = iota
	PageCPU
	PageMemory
	PageDisk
	PageNetwork
	PageSystem
)

var pageNames = []string{"Home", "CPU", "Memory", "Disk", "Network", "System"}

type Model struct {
	provider provider.MetricsProvider
	metrics  *metrics.SystemMetrics
	err      error

	loading     bool
	width       int
	height      int
	lastUpdated time.Time
	page        Page
	scroll      int

	selectedNetwork int
	selectedDisk    int

	cpuHistory      []float64
	memoryHistory   []float64
	downloadHistory []float64
	uploadHistory   []float64
	diskHistory     []float64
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
