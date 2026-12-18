package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/pkg/browser"
)

func (bm BaseModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if bm.showSwitcher {
			switch msg.String() {
			case "up", "k":
				if bm.cursor > 0 {
					bm.cursor--
				}
			case "down", "j":
				if bm.cursor < len(viewOptions)-1 {
					bm.cursor++
				}
			case "enter":
				bm.currentView = viewOptions[bm.cursor].view
				bm.showSwitcher = false
			case "q", "esc":
				bm.showSwitcher = false
			case "s":
				bm.showSwitcher = false
			case "/":
				bm.showSwitcher = false
				bm.showKeybinding = true
			case "g":
				_ = browser.OpenURL("https://github.com/orionnmm/pulse")
			}
			return bm, nil
		}
		if bm.showKeybinding {
			switch msg.String() {
			case "q", "esc", "/", "enter":
				bm.showKeybinding = false
			case "s":
				bm.showKeybinding = false
				bm.cursor = int(bm.currentView)
				bm.showSwitcher = true
			}
			return bm, nil
		}

		switch msg.String() {
		case "g":
			_ = browser.OpenURL("https://github.com/orionnmm/pulse")
		case "q", "ctrl+c":
			bm.showSwitcher = false
			return bm, tea.Quit

		// Show switcher popup
		case "s":
			bm.cursor = int(bm.currentView)
			bm.showSwitcher = true
			return bm, nil

		// Show key binding popup
		case "/":
			bm.showKeybinding = true
			return bm, nil
		}

		var cmd tea.Cmd
		switch bm.currentView {
		case viewServer:
			bm.server, cmd = bm.server.Update(msg)

		}
		return bm, cmd

	case tea.WindowSizeMsg:
		bm.width = msg.Width
		bm.height = msg.Height
	}
	var cmd1, cmd2 tea.Cmd
	bm.server, cmd1 = bm.server.Update(msg)
	// bm.app, cmd2 = m.app.Update(msg)
	cmds = append(cmds, cmd1, cmd2)

	return bm, tea.Batch(cmds...)
}
