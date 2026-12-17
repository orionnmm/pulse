package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/orionnmm/pulse/internal/provider"
	"github.com/orionnmm/pulse/internal/tui/server"
)

type activeView int

const (
	viewServer activeView = iota
	viewAppBackend
)

type viewOption struct {
	title string
	desc  string
	view  activeView
}

var viewOptions = []viewOption{
	{"Server Monitor", "CPU, Memory, Disk, Network", viewServer},
	{"Application Backend", "HTTP, JVM/Go Runtime, DB Pool", viewAppBackend},
}

type BaseModel struct {
	loading        bool
	width          int
	height         int
	currentView    activeView
	showSwitcher   bool
	showKeybinding bool
	cursor         int

	server server.Model
}

func NewBaseModel(p provider.MetricsProvider) BaseModel {
	return BaseModel{
		loading:     true,
		currentView: viewServer,
		server:      server.NewModel(p),
	}
}

func (bm BaseModel) Init() tea.Cmd {
	return tea.Batch(
		bm.server.Init(),
	)
}
