package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// NodeDetailsMsg contains all GPU data for a node
type NodeDetailsMsg struct {
	NodeName     string
	GPUs         []types.GPUMetrics
	InitialGPUID int
}

// DetailsViewModel handles the detailed GPU information view
type DetailsViewModel struct {
	nodeName    string
	nodeGPUs    []types.GPUMetrics // All GPUs in the node
	selectedGPU int                // Index of currently selected GPU
	width       int
	height      int
}

// NewDetailsViewModel creates a new details view model
func NewDetailsViewModel() *DetailsViewModel {
	return &DetailsViewModel{}
}

// Update handles messages for the details view
func (d *DetailsViewModel) Update(msg tea.Msg) (*DetailsViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case GPUSelectedMsg:
		d.nodeName = msg.NodeName
		// We'll get the full node data later, for now just initialize
		d.selectedGPU = 0

	case tea.KeyMsg:
		return d.handleKeyPress(msg)

	case NodeDetailsMsg:
		// Handle full node data with all GPUs
		d.nodeName = msg.NodeName
		d.nodeGPUs = msg.GPUs
		d.selectedGPU = 0
		if len(d.nodeGPUs) > 0 {
			// Find the initially selected GPU by ID if provided
			for i, gpu := range d.nodeGPUs {
				if gpu.DeviceID == msg.InitialGPUID {
					d.selectedGPU = i
					break
				}
			}
		}
	}

	return d, nil
}

// handleKeyPress processes key presses in details view
func (d *DetailsViewModel) handleKeyPress(msg tea.KeyMsg) (*DetailsViewModel, tea.Cmd) {
	switch msg.String() {
	case "left", "h":
		d.navigateLeft()
	case "right", "l":
		d.navigateRight()
	}
	return d, nil
}

// SetSize updates the dimensions
func (d *DetailsViewModel) SetSize(width, height int) tea.Cmd {
	d.width = width
	d.height = height
	return nil
}

// LoadGPU loads detailed information for a specific GPU
func (d *DetailsViewModel) LoadGPU(nodeName string, gpuID int, gpuData types.GPUMetrics) {
	d.nodeName = nodeName
	d.nodeGPUs = []types.GPUMetrics{gpuData}
	d.selectedGPU = 0
}

// LoadNode loads all GPUs for a node
func (d *DetailsViewModel) LoadNode(nodeName string, gpus []types.GPUMetrics, selectedGPUID int) {
	d.nodeName = nodeName
	d.nodeGPUs = gpus
	d.selectedGPU = 0

	// Find the selected GPU by ID
	for i, gpu := range gpus {
		if gpu.DeviceID == selectedGPUID {
			d.selectedGPU = i
			break
		}
	}
}

// navigateLeft moves to the previous GPU
func (d *DetailsViewModel) navigateLeft() {
	if len(d.nodeGPUs) > 1 && d.selectedGPU > 0 {
		d.selectedGPU--
	}
}

// navigateRight moves to the next GPU
func (d *DetailsViewModel) navigateRight() {
	if len(d.nodeGPUs) > 1 && d.selectedGPU < len(d.nodeGPUs)-1 {
		d.selectedGPU++
	}
}

// View renders the detailed GPU view
func (d *DetailsViewModel) View() string {
	if d.nodeName == "" || len(d.nodeGPUs) == 0 {
		return "No GPU selected"
	}

	// Get currently selected GPU data
	currentGPU := d.nodeGPUs[d.selectedGPU]

	var content strings.Builder

	// Header with navigation info
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(d.width - 4)

	header := fmt.Sprintf("GPU Details: %s GPU %d/%d (Device #%d)",
		d.nodeName, d.selectedGPU+1, len(d.nodeGPUs), currentGPU.DeviceID)
	content.WriteString(headerStyle.Render(header))
	content.WriteString("\n\n")

	// GPU Information
	infoStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1).
		Width(d.width - 4)

	var info strings.Builder
	info.WriteString(fmt.Sprintf("Device: %s\n", currentGPU.Name))
	info.WriteString(fmt.Sprintf("Device ID: %d\n", currentGPU.DeviceID))
	info.WriteString("\n")

	// Current Metrics
	info.WriteString(lipgloss.NewStyle().Bold(true).Render("Current Metrics:"))
	info.WriteString("\n")
	info.WriteString(fmt.Sprintf("├─ Utilization: %.1f%%\n", currentGPU.ComputeUtilization))
	info.WriteString(fmt.Sprintf("├─ Memory: %.1f/%.1f GB (%.1f%%)\n",
		float64(currentGPU.MemoryUsed)/(1024*1024*1024),
		float64(currentGPU.MemoryTotal)/(1024*1024*1024),
		currentGPU.MemoryUtilization))
	info.WriteString(fmt.Sprintf("├─ Temperature: %.1f°C\n", currentGPU.Temperature))
	info.WriteString(fmt.Sprintf("└─ Power: %.1fW\n", currentGPU.PowerUsage))
	info.WriteString("\n")

	// Performance indicators
	info.WriteString(lipgloss.NewStyle().Bold(true).Render("Performance Indicators:"))
	info.WriteString("\n")

	utilizationStatus := d.getUtilizationStatus(currentGPU.ComputeUtilization)
	memoryStatus := d.getMemoryStatus(currentGPU.MemoryUtilization)
	temperatureStatus := d.getTemperatureStatus(currentGPU.Temperature)

	info.WriteString(fmt.Sprintf("├─ Compute: %s\n", utilizationStatus))
	info.WriteString(fmt.Sprintf("├─ Memory: %s\n", memoryStatus))
	info.WriteString(fmt.Sprintf("└─ Thermal: %s\n", temperatureStatus))
	info.WriteString("\n")

	// Trends section (placeholder)
	info.WriteString(lipgloss.NewStyle().Bold(true).Render("Trends (Last Hour):"))
	info.WriteString("\n")
	info.WriteString("┌─────────────────────────────┐\n")
	info.WriteString("│    ▄▆█▇▆▅▄▃▂▁▂▃▄▅▆▇█       │\n")
	info.WriteString("│                             │\n")
	info.WriteString("└─────────────────────────────┘\n")

	content.WriteString(infoStyle.Render(info.String()))
	content.WriteString("\n")

	// Footer with controls
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 0, 0, 0)

	var footer string
	if len(d.nodeGPUs) > 1 {
		footer = "←/→: Navigate GPUs | Esc: Return to metrics view"
	} else {
		footer = "Esc: Return to metrics view"
	}
	content.WriteString(footerStyle.Render(footer))

	return content.String()
}

// getUtilizationStatus returns a status string for GPU utilization
func (d *DetailsViewModel) getUtilizationStatus(utilization float64) string {
	style := lipgloss.NewStyle()

	if utilization >= 90 {
		return style.Foreground(lipgloss.Color("196")).Render("High Load")
	} else if utilization >= 60 {
		return style.Foreground(lipgloss.Color("226")).Render("Active")
	} else if utilization >= 20 {
		return style.Foreground(lipgloss.Color("46")).Render("Moderate")
	} else {
		return style.Foreground(lipgloss.Color("21")).Render("Low/Idle")
	}
}

// getMemoryStatus returns a status string for memory utilization
func (d *DetailsViewModel) getMemoryStatus(memoryUtil float64) string {
	style := lipgloss.NewStyle()

	if memoryUtil >= 90 {
		return style.Foreground(lipgloss.Color("196")).Render("Nearly Full")
	} else if memoryUtil >= 70 {
		return style.Foreground(lipgloss.Color("208")).Render("High Usage")
	} else if memoryUtil >= 30 {
		return style.Foreground(lipgloss.Color("46")).Render("Normal")
	} else {
		return style.Foreground(lipgloss.Color("21")).Render("Low Usage")
	}
}

// getTemperatureStatus returns a status string for temperature
func (d *DetailsViewModel) getTemperatureStatus(temperature float64) string {
	style := lipgloss.NewStyle()

	if temperature >= 85 {
		return style.Foreground(lipgloss.Color("196")).Render("Hot")
	} else if temperature >= 70 {
		return style.Foreground(lipgloss.Color("208")).Render("Warm")
	} else if temperature >= 50 {
		return style.Foreground(lipgloss.Color("46")).Render("Normal")
	} else {
		return style.Foreground(lipgloss.Color("21")).Render("Cool")
	}
}
