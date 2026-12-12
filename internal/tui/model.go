package tui

import (
	"time"

	// "github.com/charmbracelet/bubbles/viewport"
	// tea "github.com/charmbracelet/bubbletea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/orionnmm/pulse/internal/provider"
)

type Model struct {
	provider provider.MetricsProvider

	metrics *metrics.SystemMetrics
	err     error

	loading     bool
	width       int
	height      int
	lastUpdated time.Time
	viewport    viewport.Model
}

func NewModel(p provider.MetricsProvider) Model {
	vp := viewport.New(viewport.WithWidth(80), viewport.WithHeight(24))
	return Model{
		provider: p,
		loading:  true,
		viewport: vp,
	}
}

func (m Model) Init() tea.Cmd {
	return fetchMetrics(m.provider)
}
