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

	footer := styl.FooterStyle.Render("\n\n[s] switch monitor  •  [/] keybindings  •  [q] quit")
	baseView := strings.Join([]string{content, footer}, "")
	if bm.showSwitcher {
		return overlayCenter(baseView, bm.renderModal(), bm.width, bm.height)
	}
	if bm.showKeybinding {
		return overlayCenter(baseView, bm.renderKeybindingModal(), bm.width, bm.height)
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

func (BaseModel) renderKeybindingModal() string {
	var b strings.Builder
	b.WriteString(modalTitleStyle.Render("Keyboard Shortcuts"))
	b.WriteString("\n\n")
	for _, binding := range keybindings {
		b.WriteString(keyStyle.Render(binding.key))
		b.WriteString("  ")
		b.WriteString(descStyle.Render(binding.desc))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Faint(true).Render("esc or / close  •  s switch monitor"))
	return keybindingModalStyle.Render(b.String())
}

type keybinding struct {
	key  string
	desc string
}

var keybindings = []keybinding{
	{"1–6", "Open Home, CPU, RAM, Disk, Network, System"},
	{"Tab / →", "Next page"},
	{"Shift+Tab / ←", "Previous page"},
	{"↑ / ↓", "Select a disk or network interface"},
	{"PgUp / PgDn", "Scroll the current page"},
	{"Home / End", "Jump to the top or bottom"},
	{"s", "Open the monitor switcher"},
	{"/", "Open this shortcut list"},
	{"g", "Open the PULSE GitHub page"},
	{"q", "Quit"},
}

var (
	modalTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#BB9AF7"))
	keyStyle        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5EEAD4")).Width(16)

	modalStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 3).
			Width(50)

	keybindingModalStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#7D56F4")).
				Padding(1, 3).
				Width(76)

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
