package main

import (
	"log"

	// tea "github.com/charmbracelet/bubbletea"
	tea "charm.land/bubbletea/v2"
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
	log.Println("[INFO] pulse is starting...")

	cpu := cpucollector.NewCollector()
	memory := memorycollector.NewCollector()
	disk := diskcollector.NewCollector()
	network := networkcollector.NewCollector()
	system := systemcollector.NewCollector()

	pulseAgent := agent.NewAgent(
		cpu,
		memory,
		disk,
		network,
		system,
	)

	metricsProvider := provider.NewLocalProvider(pulseAgent)

	model := tui.NewModel(metricsProvider)

	program := tea.NewProgram(
		model,
	)

	if _, err := program.Run(); err != nil {
		log.Fatalf("[ERROR] pulse failed: %v", err)
	}
}
