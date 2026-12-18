package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	styl "github.com/orionnmm/pulse/internal/tui/styles"
)

func (bm BaseModel) View() string {
	var content string

	switch bm.currentView {
	case viewServer:
		content = bm.server.View()
	case viewAppBackend:
		content = "COMMING SOON"
	}

	footer := styl.FooterStyle.Render("\n\n[s] switch monitor  •  [/] keys binding  •  [q] quit")
	baseView := strings.Join([]string{content, footer}, "")
	if bm.showSwitcher {
		return overlayCenter(baseView, bm.renderModal(), bm.width, bm.height)
	}
	return baseView
}

// overlayCenter stamps fg (the popup) onto the center of bg (the live dashboard)
func overlayCenter(bg, fg string, width, height int) string {
	if width <= 0 || height <= 0 {
		return fg
	}

	bgPlaced := lipgloss.Place(width, height, lipgloss.Left, lipgloss.Top, bg)
	fgWidth, fgHeight := lipgloss.Size(fg)

	startX := max(0, (width-fgWidth)/2)
	startY := max(0, (height-fgHeight)/2)

	comp := lipgloss.NewCompositor(
		lipgloss.NewLayer(bgPlaced),
		lipgloss.NewLayer(fg).X(startX).Y(startY).Z(1),
	)
	return comp.Render()
}

func (m BaseModel) renderModal() string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#BB9AF7")).Render("Switch Monitor View") + "\n\n")

	for i, opt := range viewOptions {
		if i == m.cursor {
			b.WriteString(selectedStyle.Render("▸ "+opt.title) + "\n")
		} else {
			b.WriteString(normalStyle.Render("  "+opt.title) + "\n")
		}
		b.WriteString(descStyle.Render(opt.desc) + "\n\n")
	}

	b.WriteString(lipgloss.NewStyle().Faint(true).Render("↑/↓ navigate • enter confirm • esc close"))
	return modalStyle.Render(b.String())
}

var (
	modalStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 3).
			Width(50)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C0CAF5")).
			Padding(0, 1)

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565F89")).
			PaddingLeft(2)
)
