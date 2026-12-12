package main

import (
	"context"
	"log"
	"time"

	"github.com/orionnmm/pulse/internal/agent"
	cpucollector "github.com/orionnmm/pulse/internal/collector/cpu"
	diskcollector "github.com/orionnmm/pulse/internal/collector/disk"
	memorycollector "github.com/orionnmm/pulse/internal/collector/memory"
	networkcollector "github.com/orionnmm/pulse/internal/collector/network"
	systemcollector "github.com/orionnmm/pulse/internal/collector/system"
	"github.com/orionnmm/pulse/internal/provider"
)

func main() {
	log.Printf("[INFO] pulse is starting...")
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
	// result, err := metricsProvider.Collect(context.Background())
	// if err != nil {
	// 	log.Printf("Some metrics could not be collected: %v", err)
	// }

	// if result == nil {
	// 	log.Fatal("No metrics available")
	// }

	// log.Printf("Hostname: %s\n", result.SystemInfo.Hostname)
	// log.Printf("CPU Usage: %.2f%%\n", result.CPU.UsagePercent)
	// log.Printf("Memory Usage: %.2f%%\n", result.Memory.UsagePercent)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		result, err := metricsProvider.Collect(context.Background())

		if err != nil {
			log.Printf("[WARN] collection error: %v", err)
		}

		if result != nil {
			log.Printf("Hostname: %s", result.SystemInfo.Hostname)
			log.Printf("CPU Usage: %.2f%%", result.CPU.UsagePercent)
			log.Printf("Memory Usage: %.2f%%", result.Memory.UsagePercent)
		}

		<-ticker.C
	}
}
