package tui

import (
	"context"
	"time"

	// tea "github.com/charmbracelet/bubbletea"
	tea "charm.land/bubbletea/v2"
	"github.com/orionnmm/pulse/internal/metrics"
	"github.com/orionnmm/pulse/internal/provider"
)

type metricsMsg struct {
	metrics *metrics.SystemMetrics
	err     error
}

type tickMsg time.Time

func fetchMetrics(p provider.MetricsProvider) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()
		result, err := p.Collect(ctx)

		return metricsMsg{
			metrics: result,
			err:     err,
		}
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
		case "q", "ctrl+c":
			return m, tea.Quit
		}

		// Let viewport handle scrolling keys.
		var cmd tea.Cmd
		// m.viewport, cmd = m.viewport.Update(msg)
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height)

		m.viewport.SetContent(m.renderContent())

	case metricsMsg:
		m.metrics = msg.metrics
		m.err = msg.err
		m.loading = false

		if msg.metrics != nil {
			m.lastUpdated = time.Now()
		}

		m.viewport.SetContent(m.renderContent())

		return m, tick()

	case tickMsg:
		return m, fetchMetrics(m.provider)
	}

	return m, nil
}
