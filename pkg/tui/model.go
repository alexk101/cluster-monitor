package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// MetricsUpdater defines the interface for updating metrics
type MetricsUpdater interface {
	UpdateMetrics(ctx context.Context) error
	GetMetrics() types.ClusterMetrics
}

// Model represents the TUI model for Bubble Tea
type Model struct {
	updater         MetricsUpdater
	metrics         types.ClusterMetrics
	updating        bool
	err             error
	lastUpdate      time.Time
	selectedNode    int
	selectedGPU     int
	refreshInterval time.Duration
}

// NewModel creates a new TUI model
func NewModel(updater MetricsUpdater, refreshInterval time.Duration) Model {
	return Model{
		updater:         updater,
		refreshInterval: refreshInterval,
		selectedNode:    0,
		selectedGPU:     0,
	}
}

// Messages for Bubble Tea
type UpdateMsg struct{}
type MetricsMsg types.ClusterMetrics
type ErrMsg error

// Legacy aliases for backward compatibility
type updateMsg = UpdateMsg
type metricsMsg = MetricsMsg
type errMsg = ErrMsg

// Init initializes the TUI model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
			return updateMsg{}
		}),
		m.updateMetrics(),
	)
}

// updateMetrics command to fetch metrics
func (m Model) updateMetrics() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := m.updater.UpdateMetrics(ctx)
		if err != nil {
			return errMsg(err)
		}

		metrics := m.updater.GetMetrics()
		return metricsMsg(metrics)
	}
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "r":
			m.updating = true
			return m, m.updateMetrics()
		case "up", "k":
			if m.selectedNode > 0 {
				m.selectedNode--
				m.selectedGPU = 0
			}
		case "down", "j":
			if m.selectedNode < len(m.metrics.Nodes)-1 {
				m.selectedNode++
				m.selectedGPU = 0
			}
		case "left", "h":
			if m.selectedGPU > 0 {
				m.selectedGPU--
			}
		case "right", "l":
			if m.selectedNode < len(m.metrics.Nodes) && m.selectedGPU < len(m.metrics.Nodes[m.selectedNode].GPUs)-1 {
				m.selectedGPU++
			}
		}

	case updateMsg:
		m.updating = true
		return m, tea.Batch(
			tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
				return updateMsg{}
			}),
			m.updateMetrics(),
		)

	case metricsMsg:
		m.metrics = types.ClusterMetrics(msg)
		m.updating = false
		m.lastUpdate = time.Now()
		m.err = nil

	case errMsg:
		m.err = msg
		m.updating = false
	}

	return m, nil
}

// View renders the TUI
func (m Model) View() string {
	var sb strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1)

	title := fmt.Sprintf("GPU Cluster Monitor - Job %d", m.metrics.JobID)
	if m.updating {
		title += " (Updating...)"
	}

	sb.WriteString(headerStyle.Render(title))
	sb.WriteString("\n\n")

	// Status line
	statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	if m.err != nil {
		statusStyle = statusStyle.Foreground(lipgloss.Color("196"))
		sb.WriteString(statusStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	} else if !m.lastUpdate.IsZero() {
		sb.WriteString(statusStyle.Render(fmt.Sprintf("Last updated: %s", m.lastUpdate.Format("15:04:05"))))
	}
	sb.WriteString("\n\n")

	// Node list and metrics
	if len(m.metrics.Nodes) == 0 {
		sb.WriteString("No nodes found. Press 'r' to refresh.\n")
	} else {
		sb.WriteString(m.renderNodes())
	}

	// Help
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderTop(true).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 0, 0, 0)

	help := "Controls: ↑/↓ or j/k: Select node, ←/→ or h/l: Select GPU, r: Refresh, q: Quit"
	sb.WriteString("\n")
	sb.WriteString(helpStyle.Render(help))

	return sb.String()
}

// renderNodes renders the list of nodes and their GPU metrics
func (m Model) renderNodes() string {
	var sb strings.Builder

	for nodeIdx, node := range m.metrics.Nodes {
		// Node header
		nodeStyle := lipgloss.NewStyle().Bold(true)
		if nodeIdx == m.selectedNode {
			nodeStyle = nodeStyle.
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("63"))
		}

		nodeTitle := fmt.Sprintf("Node: %s", node.NodeName)
		if node.Error != "" {
			nodeTitle += fmt.Sprintf(" (Error: %s)", node.Error)
			nodeStyle = nodeStyle.Foreground(lipgloss.Color("196"))
		}

		sb.WriteString(nodeStyle.Render(nodeTitle))
		sb.WriteString("\n")

		// GPU metrics
		if len(node.GPUs) == 0 {
			sb.WriteString("  No GPUs found\n")
		} else {
			sb.WriteString(m.renderGPUs(node.GPUs, nodeIdx))
		}

		sb.WriteString("\n")
	}

	return sb.String()
}

// renderGPUs renders the GPU metrics for a node
func (m Model) renderGPUs(gpus []types.GPUMetrics, nodeIdx int) string {
	var sb strings.Builder

	for gpuIdx, gpu := range gpus {
		gpuStyle := lipgloss.NewStyle().Padding(0, 2)

		if nodeIdx == m.selectedNode && gpuIdx == m.selectedGPU {
			gpuStyle = gpuStyle.
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("33"))
		}

		// GPU info line
		gpuInfo := fmt.Sprintf("GPU %d: %s", gpu.DeviceID, gpu.Name)
		sb.WriteString(gpuStyle.Render(gpuInfo))
		sb.WriteString("\n")

		// Metrics
		metricsStyle := lipgloss.NewStyle().Padding(0, 4)

		if nodeIdx == m.selectedNode && gpuIdx == m.selectedGPU {
			metricsStyle = metricsStyle.
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("33"))
		}

		metrics := []string{
			fmt.Sprintf("Compute: %.1f%%", gpu.ComputeUtilization),
			fmt.Sprintf("Memory: %.1f%%", gpu.MemoryUtilization),
		}

		if gpu.Temperature > 0 {
			metrics = append(metrics, fmt.Sprintf("Temp: %.1f°C", gpu.Temperature))
		}

		if gpu.PowerUsage > 0 {
			metrics = append(metrics, fmt.Sprintf("Power: %.1fW", gpu.PowerUsage))
		}

		if gpu.MemoryTotal > 0 {
			memUsedGB := float64(gpu.MemoryUsed) / (1024 * 1024 * 1024)
			memTotalGB := float64(gpu.MemoryTotal) / (1024 * 1024 * 1024)
			metrics = append(metrics, fmt.Sprintf("Memory: %.1f/%.1f GB", memUsedGB, memTotalGB))
		}

		for _, metric := range metrics {
			sb.WriteString(metricsStyle.Render(metric))
			sb.WriteString("\n")
		}
	}

	return sb.String()
}
