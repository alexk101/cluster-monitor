package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// HelpViewModel handles the help overlay
type HelpViewModel struct {
	width  int
	height int
}

// NewHelpViewModel creates a new help view model
func NewHelpViewModel() *HelpViewModel {
	return &HelpViewModel{}
}

// Update handles messages for the help view
func (h *HelpViewModel) Update(msg tea.Msg) (*HelpViewModel, tea.Cmd) {
	return h, nil
}

// SetSize updates the dimensions
func (h *HelpViewModel) SetSize(width, height int) tea.Cmd {
	h.width = width
	h.height = height
	return nil
}

// View renders the help overlay
func (h *HelpViewModel) View() string {
	var content strings.Builder

	// Main container style
	containerStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(1).
		Width(h.width - 4).
		Height(h.height - 4)

	var help strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Align(lipgloss.Center).
		Width(h.width - 8)

	help.WriteString(titleStyle.Render("GPU Cluster Monitor - Help"))
	help.WriteString("\n\n")

	// Main Menu Controls
	sectionStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("226"))

	help.WriteString(sectionStyle.Render("Main Menu Controls:"))
	help.WriteString("\n")
	help.WriteString("  ↑/↓ or j/k     Navigate jobs\n")
	help.WriteString("  Enter          Enter metrics view (running jobs only)\n")
	help.WriteString("  r              Refresh job list\n")
	help.WriteString("  q              Quit application\n")
	help.WriteString("  ?              Show/hide this help\n")
	help.WriteString("\n")

	// Metrics View Controls
	help.WriteString(sectionStyle.Render("Metrics View Controls:"))
	help.WriteString("\n")
	help.WriteString("  ←/→ or h/l     Switch between metrics\n")
	help.WriteString("  ↑/↓ or j/k     Navigate nodes\n")
	help.WriteString("  Enter          Show detailed GPU information\n")
	help.WriteString("  f              Cycle view mode (all/problematic/idle)\n")
	help.WriteString("  t              Cycle time range (realtime/1h/4h/24h)\n")
	help.WriteString("  r              Refresh metrics\n")
	help.WriteString("  Esc            Return to main menu\n")
	help.WriteString("\n")

	// Available Metrics
	help.WriteString(sectionStyle.Render("Available Metrics:"))
	help.WriteString("\n")
	help.WriteString("  GPU Utilization    Compute usage percentage\n")
	help.WriteString("  Memory Utilization Memory usage percentage\n")
	help.WriteString("  Memory Usage       Absolute memory usage (GB)\n")
	help.WriteString("  Temperature        GPU temperature (°C)\n")
	help.WriteString("  Power Usage        Power consumption (W)\n")
	help.WriteString("\n")

	// Color Legend
	help.WriteString(sectionStyle.Render("Color Legend:"))
	help.WriteString("\n")
	help.WriteString("  ")
	help.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("21")).Render("██"))
	help.WriteString(" Low/Idle        ")
	help.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("46")).Render("██"))
	help.WriteString(" Normal\n")
	help.WriteString("  ")
	help.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("226")).Render("██"))
	help.WriteString(" Active          ")
	help.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("208")).Render("██"))
	help.WriteString(" Warning\n")
	help.WriteString("  ")
	help.WriteString(lipgloss.NewStyle().Background(lipgloss.Color("196")).Render("██"))
	help.WriteString(" Critical        ")
	help.WriteString("                   \n")
	help.WriteString("\n")

	// Status Indicators
	help.WriteString(sectionStyle.Render("Job Status Indicators:"))
	help.WriteString("\n")
	help.WriteString("  ✓  Healthy      All GPUs working normally\n")
	help.WriteString("  ⚠  Warning      Some issues detected\n")
	help.WriteString("  ✗  Critical     Serious problems\n")
	help.WriteString("  ?  Unknown      Cannot determine status\n")
	help.WriteString("  ⏳ Pending      Job waiting in queue\n")
	help.WriteString("  ✅ Completed    Job finished successfully\n")
	help.WriteString("  ❌ Failed       Job failed\n")
	help.WriteString("  🚫 Cancelled    Job was cancelled\n")
	help.WriteString("\n")

	// Tips
	help.WriteString(sectionStyle.Render("Tips:"))
	help.WriteString("\n")
	help.WriteString("  • Use development mode: --dev --scenario=frontier\n")
	help.WriteString("  • Filter views to focus on problematic nodes only\n")
	help.WriteString("  • Historical time ranges help identify trends\n")
	help.WriteString("  • Color patterns quickly show cluster-wide issues\n")
	help.WriteString("\n")

	// Footer
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Align(lipgloss.Center).
		Width(h.width - 8)

	help.WriteString(footerStyle.Render("Press ? or Esc to close this help"))

	content.WriteString(containerStyle.Render(help.String()))

	return content.String()
}
