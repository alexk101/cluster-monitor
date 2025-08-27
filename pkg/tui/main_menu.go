package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// MainMenuModel handles the main job selection menu
type MainMenuModel struct {
	jobsProvider JobsProvider
	jobs         []types.JobInfo
	selectedIdx  int
	width        int
	height       int
	loading      bool
	err          error
	lastUpdate   time.Time
}

// NewMainMenuModel creates a new main menu model
func NewMainMenuModel(provider JobsProvider) *MainMenuModel {
	return &MainMenuModel{
		jobsProvider: provider,
		jobs:         make([]types.JobInfo, 0),
		selectedIdx:  0,
		loading:      false,
	}
}

// Messages for main menu
type jobsLoadedMsg []types.JobInfo
type jobsErrorMsg error

// Init initializes the main menu
func (m *MainMenuModel) Init() tea.Cmd {
	return m.loadJobs()
}

// Update handles messages for the main menu
func (m *MainMenuModel) Update(msg tea.Msg) (*MainMenuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case jobsLoadedMsg:
		m.jobs = []types.JobInfo(msg)
		m.loading = false
		m.lastUpdate = time.Now()
		m.err = nil

	case jobsErrorMsg:
		m.err = msg
		m.loading = false
	}

	return m, nil
}

// handleKeyPress processes key presses in the main menu
func (m *MainMenuModel) handleKeyPress(msg tea.KeyMsg) (*MainMenuModel, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.selectedIdx > 0 {
			m.selectedIdx--
		}

	case "down", "j":
		if m.selectedIdx < len(m.jobs)-1 {
			m.selectedIdx++
		}

	case "enter":
		if len(m.jobs) > 0 && m.selectedIdx < len(m.jobs) {
			selectedJob := m.jobs[m.selectedIdx]
			// Only allow entering metrics view for running jobs
			if selectedJob.State == types.JobStateRunning {
				return m, func() tea.Msg {
					return JobSelectedMsg(selectedJob.JobID)
				}
			}
		}

	case "r":
		return m, m.Refresh()
	}

	return m, nil
}

// loadJobs loads the jobs list
func (m *MainMenuModel) loadJobs() tea.Cmd {
	m.loading = true
	return func() tea.Msg {
		jobs, err := m.jobsProvider.GetUserJobs()
		if err != nil {
			return jobsErrorMsg(err)
		}
		return jobsLoadedMsg(jobs)
	}
}

// Refresh refreshes the jobs list
func (m *MainMenuModel) Refresh() tea.Cmd {
	return m.loadJobs()
}

// SetSize updates the dimensions
func (m *MainMenuModel) SetSize(width, height int) tea.Cmd {
	m.width = width
	m.height = height
	return nil
}

// View renders the main menu
func (m *MainMenuModel) View() string {
	var content strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1).
		Width(m.width - 4)

	header := "GPU Cluster Monitor - Your Jobs"
	content.WriteString(headerStyle.Render(header))
	content.WriteString("\n\n")

	// Loading or error state
	if m.loading {
		content.WriteString("Loading jobs...\n")
		return content.String()
	}

	if m.err != nil {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		content.WriteString(errorStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		content.WriteString("\n")
		return content.String()
	}

	// Jobs list
	if len(m.jobs) == 0 {
		content.WriteString("No jobs found.\n")
		return content.String()
	}

	// Table header
	headerRowStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("246")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(lipgloss.Color("240"))

	headerRow := fmt.Sprintf("%-8s %-20s %-12s %-8s %-12s %-6s %s",
		"Job ID", "Name", "State", "Nodes", "Runtime", "Status", "Command")
	content.WriteString(headerRowStyle.Render(headerRow))
	content.WriteString("\n")

	// Job rows
	for i, job := range m.jobs {
		row := m.renderJobRow(job, i == m.selectedIdx)
		content.WriteString(row)
		content.WriteString("\n")
	}

	// Footer with controls
	content.WriteString("\n")
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 0, 0, 0)

	footer := "Controls: ↑/↓ or j/k: Navigate, Enter: View metrics (running jobs), r: Refresh, q: Quit"
	content.WriteString(footerStyle.Render(footer))

	return content.String()
}

// renderJobRow renders a single job row
func (m *MainMenuModel) renderJobRow(job types.JobInfo, selected bool) string {
	// Base style
	rowStyle := lipgloss.NewStyle().Padding(0, 1)

	// Selection highlighting
	if selected {
		rowStyle = rowStyle.
			Background(lipgloss.Color("63")).
			Foreground(lipgloss.Color("15"))
	}

	// Status indicator
	statusIcon := m.getStatusIcon(job.Status, job.State)

	// Format runtime
	runtime := m.formatDuration(job.Runtime)
	if job.State == types.JobStatePending {
		runtime = m.formatDuration(job.QueueTime)
	}

	// Truncate command if too long
	command := job.Command
	if len(command) > 30 {
		command = command[:27] + "..."
	}

	// Format the row
	row := fmt.Sprintf("%-8d %-20s %-12s %-8d %-12s %-6s %s",
		job.JobID,
		m.truncateString(job.Name, 20),
		string(job.State),
		job.NodeCount,
		runtime,
		statusIcon,
		command,
	)

	return rowStyle.Render(row)
}

// getStatusIcon returns the appropriate status icon
func (m *MainMenuModel) getStatusIcon(status types.JobStatus, state types.JobState) string {
	if state != types.JobStateRunning {
		switch state {
		case types.JobStatePending:
			return "⏳"
		case types.JobStateCompleted:
			return "✅"
		case types.JobStateFailed:
			return "❌"
		case types.JobStateCancelled:
			return "🚫"
		default:
			return "❓"
		}
	}

	switch status {
	case types.JobStatusHealthy:
		return "✓"
	case types.JobStatusWarning:
		return "⚠"
	case types.JobStatusCritical:
		return "✗"
	default:
		return "?"
	}
}

// formatDuration formats a duration in a human-readable way
func (m *MainMenuModel) formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	} else if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		minutes := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh%dm", hours, minutes)
	} else {
		days := int(d.Hours()) / 24
		hours := int(d.Hours()) % 24
		return fmt.Sprintf("%dd%dh", days, hours)
	}
}

// truncateString truncates a string to a maximum length
func (m *MainMenuModel) truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
