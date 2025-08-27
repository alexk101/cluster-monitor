package main

import (
	"flag"
	"log"
	"os"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexk101/cluster-monitor/pkg/mock"
	"github.com/alexk101/cluster-monitor/pkg/tui"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

func main() {
	// Command line flags
	var (
		devMode   = flag.Bool("dev", false, "Enable development mode with mock data")
		scenario  = flag.String("scenario", "default", "Development scenario (frontier, mixed_cluster, large_job, large32, unstable)")
		jobIDFlag = flag.Uint("job", 0, "Job ID to monitor")
	)
	flag.Parse()

	// Get job ID from various sources (keeping for compatibility)
	var jobID uint32

	if *jobIDFlag != 0 {
		jobID = uint32(*jobIDFlag)
	} else if len(flag.Args()) > 0 {
		if id, err := strconv.ParseUint(flag.Args()[0], 10, 32); err == nil {
			jobID = uint32(id)
		}
	} else if jobIDStr := os.Getenv("SLURM_JOB_ID"); jobIDStr != "" {
		if id, err := strconv.ParseUint(jobIDStr, 10, 32); err == nil {
			jobID = uint32(id)
		}
	}

	// Load configuration
	config := types.LoadConfigFromEnv()

	var app *tui.App

	if *devMode {
		log.Printf("Running in development mode with scenario: %s", *scenario)

		// Create mock providers
		jobsProvider := mock.NewMockJobsProvider()

		// Create mock monitor
		mon := mock.NewConfigurableMockMonitor(jobID, config, *scenario)

		// Create the new TUI app
		app = tui.NewApp(jobsProvider, mon, config)

	} else {
		// Production mode: create real providers
		// TODO: Implement real jobs provider using Slurm
		log.Fatal("Production mode not yet implemented. Use --dev for now.")

		// This is what production mode would look like:
		/*
			jobsProvider := slurm.NewJobsProvider()

			gpuManager := gpu.NewManager()
			gpuManager.RegisterProvider(amd.NewProvider())

			mon := monitor.NewMonitor(jobID, config, gpuManager)
			app = tui.NewApp(jobsProvider, mon, config)
		*/
	}

	// Create and start the TUI
	program := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := program.Run(); err != nil {
		log.Fatalf("Failed to run TUI: %v", err)
	}
}
