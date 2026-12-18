package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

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

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pulse:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "--version", "-v", "version":
			if len(args) != 1 {
				return errors.New("--version does not accept arguments")
			}
			fmt.Printf("pulse version %s (commit %s, built %s)\n", version, commit, date)
			return nil
		case "upgrade", "update", "--upgrade":
			if len(args) != 1 {
				return errors.New("upgrade does not accept arguments")
			}
			return upgrade()
		case "--help", "-h", "help":
			printUsage()
			return nil
		default:
			return fmt.Errorf("unknown command %q (try 'pulse --help')", args[0])
		}
	}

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
	return nil
}

func printUsage() {
	fmt.Println("PULSE system monitor")
	fmt.Println("Usage: pulse [--version | upgrade | --help]")
	fmt.Println("  --version, -v   Show the installed version")
	fmt.Println("  upgrade         Download and install the latest release")
	fmt.Println("  update          Alias for upgrade")
	fmt.Println("  --help, -h      Show this help")
}

func upgrade() error {
	if runtime.GOOS == "windows" {
		return errors.New("automatic upgrade is not supported on Windows; download the latest release from https://github.com/orionnmm/pulse/releases")
	}

	if runtime.GOOS == "darwin" {
		if executable, err := os.Executable(); err == nil {
			if resolved, resolveErr := filepath.EvalSymlinks(executable); resolveErr == nil && strings.Contains(resolved, "/Cellar/") {
				brew, lookErr := exec.LookPath("brew")
				if lookErr != nil {
					return errors.New("PULSE is managed by Homebrew, but brew is not available in PATH")
				}
				command := exec.Command(brew, "upgrade", "pulse")
				command.Stdout = os.Stdout
				command.Stderr = os.Stderr
				if err := command.Run(); err != nil {
					return fmt.Errorf("Homebrew upgrade failed: %w", err)
				}
				return nil
			}
		}
	}

	installDir := os.Getenv("INSTALL_DIR")
	if installDir == "" {
		executable, err := os.Executable()
		if err != nil {
			return fmt.Errorf("find installed executable: %w", err)
		}
		installDir = filepath.Dir(executable)
	}

	if _, err := exec.LookPath("curl"); err != nil {
		return errors.New("curl is required to upgrade PULSE")
	}
	tempFile, err := os.CreateTemp("", "pulse-install-*.sh")
	if err != nil {
		return fmt.Errorf("create temporary installer: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("prepare temporary installer: %w", err)
	}

	const installerURL = "https://raw.githubusercontent.com/orionnmm/pulse/main/install.sh"
	command := exec.Command("curl", "-fsSL", "-o", tempPath, installerURL)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("download installer: %w", err)
	}

	command = exec.Command("sh", tempPath, "--upgrade")
	command.Env = envWithInstallDir(os.Environ(), installDir)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("upgrade failed: %w", err)
	}
	return nil
}

func envWithInstallDir(env []string, installDir string) []string {
	result := make([]string, 0, len(env)+1)
	for _, item := range env {
		if !strings.HasPrefix(item, "INSTALL_DIR=") {
			result = append(result, item)
		}
	}
	return append(result, "INSTALL_DIR="+installDir)
}
