package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/orionnmm/pulse/internal/agent"
	cpucollector "github.com/orionnmm/pulse/internal/collector/cpu"
	diskcollector "github.com/orionnmm/pulse/internal/collector/disk"
	memorycollector "github.com/orionnmm/pulse/internal/collector/memory"
	networkcollector "github.com/orionnmm/pulse/internal/collector/network"
	systemcollector "github.com/orionnmm/pulse/internal/collector/system"
	"github.com/orionnmm/pulse/internal/provider"
	"github.com/orionnmm/pulse/internal/tui"
)

func main() {
	cpu := cpucollector.NewCollector()
	memory := memorycollector.NewCollector()
	disk := diskcollector.NewCollector()
	network := networkcollector.NewCollector()
	system := systemcollector.NewCollector()

	pulseAgent := agent.NewAgent(cpu, memory, disk, network, system)
	metricsProvider := provider.NewLocalProvider(pulseAgent)

	program := tea.NewProgram(
		tui.NewBaseModel(metricsProvider),
		tea.WithAltScreen(),
	)

	if _, err := program.Run(); err != nil {
		log.Fatalf("pulse failed: %v", err)
	}
}
