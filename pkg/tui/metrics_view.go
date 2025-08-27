package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// MetricsViewModel handles the visual metrics display
type MetricsViewModel struct {
	metricsProvider  MetricsUpdater
	jobID            uint32
	metrics          types.ClusterMetrics
	currentMetric    types.MetricType
	availableMetrics []types.MetricInfo
	metricIndex      int
	viewMode         types.ViewMode
	timeRange        types.TimeRange
	colorScheme      types.ColorScheme
	width            int
	height           int
	gridLayout       types.GridLayout
	selectedNode     int
	selectedGPU      int
	loading          bool
	err              error
	lastUpdate       time.Time
}

// NewMetricsViewModel creates a new metrics view model
func NewMetricsViewModel(provider MetricsUpdater) *MetricsViewModel {
	metrics := types.GetAllMetrics()
	return &MetricsViewModel{
		metricsProvider:  provider,
		availableMetrics: metrics,
		currentMetric:    types.MetricGPUUtilization,
		metricIndex:      0,
		viewMode:         types.ViewModeAll,
		timeRange:        types.TimeRangeRealTime,
		colorScheme:      types.ColorSchemeDefault,
		selectedNode:     0,
		selectedGPU:      0,
	}
}

// Messages for metrics view
type MetricsDataMsg types.ClusterMetrics
type MetricsErrorMsg error

// Legacy aliases for backward compatibility
type metricsDataMsg = MetricsDataMsg
type metricsErrorMsg = MetricsErrorMsg

// Update handles messages for metrics view
func (m *MetricsViewModel) Update(msg tea.Msg) (*MetricsViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case metricsDataMsg:
		m.metrics = types.ClusterMetrics(msg)
		m.loading = false
		m.lastUpdate = time.Now()
		m.err = nil
		m.calculateLayout()

	case metricsErrorMsg:
		m.err = msg
		m.loading = false
	}

	return m, nil
}

// handleKeyPress processes key presses in metrics view
func (m *MetricsViewModel) handleKeyPress(msg tea.KeyMsg) (*MetricsViewModel, tea.Cmd) {
	switch msg.String() {
	case "left", "h":
		m.navigateLeft()

	case "right", "l":
		m.navigateRight()

	case "up", "k":
		m.navigateUp()

	case "down", "j":
		m.navigateDown()

	case "m":
		return m.nextMetric(), nil

	case "M", "shift+m":
		return m.previousMetric(), nil

	case "tab":
		return m.nextMetric(), nil

	case "shift+tab":
		return m.previousMetric(), nil

	case "enter":
		// Enter detailed view for selected node
		if len(m.metrics.Nodes) > 0 && m.selectedNode < len(m.metrics.Nodes) {
			node := m.metrics.Nodes[m.selectedNode]
			// Show details for the first GPU in the node, or 0 if no GPUs
			initialGPUID := 0
			if len(node.GPUs) > 0 {
				initialGPUID = node.GPUs[0].DeviceID
			}
			return m, func() tea.Msg {
				return NodeDetailsMsg{
					NodeName:     node.NodeName,
					GPUs:         node.GPUs,
					InitialGPUID: initialGPUID,
				}
			}
		}

	case "f":
		return m.cycleViewMode(), nil

	case "t":
		return m.cycleTimeRange(), nil

	case "r":
		return m, m.Refresh()
	}

	return m, nil
}

// GPU selection message
type GPUSelectedMsg struct {
	NodeName string
	GPUID    int
}

// previousMetric switches to the previous metric
func (m *MetricsViewModel) previousMetric() *MetricsViewModel {
	if m.metricIndex > 0 {
		m.metricIndex--
	} else {
		m.metricIndex = len(m.availableMetrics) - 1
	}
	m.currentMetric = m.availableMetrics[m.metricIndex].Type
	return m
}

// nextMetric switches to the next metric
func (m *MetricsViewModel) nextMetric() *MetricsViewModel {
	if m.metricIndex < len(m.availableMetrics)-1 {
		m.metricIndex++
	} else {
		m.metricIndex = 0
	}
	m.currentMetric = m.availableMetrics[m.metricIndex].Type
	return m
}

// navigateUp moves selection up in the grid
func (m *MetricsViewModel) navigateUp() {
	if m.gridLayout.Rows > 1 {
		newRow := (m.selectedNode / m.gridLayout.Columns) - 1
		if newRow >= 0 {
			m.selectedNode = newRow*m.gridLayout.Columns + (m.selectedNode % m.gridLayout.Columns)
			if m.selectedNode >= len(m.metrics.Nodes) {
				m.selectedNode = len(m.metrics.Nodes) - 1
			}
		}
	}
}

// navigateDown moves selection down in the grid
func (m *MetricsViewModel) navigateDown() {
	if m.gridLayout.Rows > 1 {
		newRow := (m.selectedNode / m.gridLayout.Columns) + 1
		if newRow < m.gridLayout.Rows {
			m.selectedNode = newRow*m.gridLayout.Columns + (m.selectedNode % m.gridLayout.Columns)
			if m.selectedNode >= len(m.metrics.Nodes) {
				m.selectedNode = len(m.metrics.Nodes) - 1
			}
		}
	}
}

// navigateLeft moves selection left in the grid
func (m *MetricsViewModel) navigateLeft() {
	if m.selectedNode > 0 {
		currentRow := m.selectedNode / m.gridLayout.Columns
		currentCol := m.selectedNode % m.gridLayout.Columns

		if currentCol > 0 {
			// Move left within the same row
			m.selectedNode--
		} else if currentRow > 0 {
			// Wrap to the end of the previous row
			prevRowLastNode := currentRow*m.gridLayout.Columns - 1
			if prevRowLastNode >= len(m.metrics.Nodes) {
				prevRowLastNode = len(m.metrics.Nodes) - 1
			}
			m.selectedNode = prevRowLastNode
		}
	}
}

// navigateRight moves selection right in the grid
func (m *MetricsViewModel) navigateRight() {
	if m.selectedNode < len(m.metrics.Nodes)-1 {
		currentRow := m.selectedNode / m.gridLayout.Columns
		currentCol := m.selectedNode % m.gridLayout.Columns

		if currentCol < m.gridLayout.Columns-1 && m.selectedNode+1 < len(m.metrics.Nodes) {
			// Move right within the same row
			m.selectedNode++
		} else if currentRow < m.gridLayout.Rows-1 {
			// Wrap to the beginning of the next row
			nextRowFirstNode := (currentRow + 1) * m.gridLayout.Columns
			if nextRowFirstNode < len(m.metrics.Nodes) {
				m.selectedNode = nextRowFirstNode
			}
		}
	}
}

// cycleViewMode cycles through view modes
func (m *MetricsViewModel) cycleViewMode() *MetricsViewModel {
	switch m.viewMode {
	case types.ViewModeAll:
		m.viewMode = types.ViewModeProblematic
	case types.ViewModeProblematic:
		m.viewMode = types.ViewModeIdle
	case types.ViewModeIdle:
		m.viewMode = types.ViewModeAll
	}
	return m
}

// cycleTimeRange cycles through time ranges
func (m *MetricsViewModel) cycleTimeRange() *MetricsViewModel {
	switch m.timeRange {
	case types.TimeRangeRealTime:
		m.timeRange = types.TimeRange1Hour
	case types.TimeRange1Hour:
		m.timeRange = types.TimeRange4Hours
	case types.TimeRange4Hours:
		m.timeRange = types.TimeRange24Hours
	case types.TimeRange24Hours:
		m.timeRange = types.TimeRangeRealTime
	}
	return m
}

// LoadJob loads metrics for a specific job
func (m *MetricsViewModel) LoadJob(jobID uint32) tea.Cmd {
	m.jobID = jobID
	m.loading = true
	return m.Refresh()
}

// SetMetric sets the current metric type
func (m *MetricsViewModel) SetMetric(metric types.MetricType) tea.Cmd {
	m.currentMetric = metric
	for i, metricInfo := range m.availableMetrics {
		if metricInfo.Type == metric {
			m.metricIndex = i
			break
		}
	}
	return nil
}

// SetViewMode sets the view mode
func (m *MetricsViewModel) SetViewMode(mode types.ViewMode) tea.Cmd {
	m.viewMode = mode
	return nil
}

// Refresh refreshes the metrics data
func (m *MetricsViewModel) Refresh() tea.Cmd {
	if m.jobID == 0 {
		return nil
	}

	m.loading = true
	return func() tea.Msg {
		// This would typically update metrics for the specific job
		// For now, we'll use the existing metrics
		metrics := m.metricsProvider.GetMetrics()
		return metricsDataMsg(metrics)
	}
}

// SetSize updates the dimensions and recalculates layout
func (m *MetricsViewModel) SetSize(width, height int) tea.Cmd {
	m.width = width
	m.height = height
	m.calculateLayout()
	return nil
}

// calculateLayout calculates the optimal grid layout for compact nodes
func (m *MetricsViewModel) calculateLayout() {
	if len(m.metrics.Nodes) == 0 {
		return
	}

	nodeCount := len(m.metrics.Nodes)
	availableWidth := m.width - 6 // Account for borders and padding

	// Calculate GPU layout within node first to estimate node width
	gpusPerNode := m.getMaxGPUsPerNode()
	gpuCols := int(math.Sqrt(float64(gpusPerNode)))
	if gpuCols < 1 {
		gpuCols = 1
	}

	// Estimate actual node width based on content:
	// - Node name: up to 16 chars (as limited in renderNode)
	// - GPU grid: gpuCols * 2 (each GPU is 2 chars: ██)
	// - Border and padding: ~6 chars (rounded border + padding)
	estimatedNodeWidth := 16 // Max node name length
	gpuGridWidth := gpuCols * 2
	if gpuGridWidth > 16 {
		estimatedNodeWidth = gpuGridWidth
	}
	estimatedNodeWidth += 6 // borders and padding (conservative)

	// Calculate maximum columns that fit in available width (be more conservative)
	maxCols := availableWidth / (estimatedNodeWidth + 2) // +2 for spacing between nodes
	if maxCols < 1 {
		maxCols = 1
	}
	if maxCols > nodeCount {
		maxCols = nodeCount
	}

	// Use the maximum columns to make best use of horizontal space
	cols := maxCols
	rows := (nodeCount + cols - 1) / cols

	m.gridLayout = types.GridLayout{
		Columns:    cols,
		Rows:       rows,
		NodeWidth:  0, // Not used anymore - dynamic sizing
		NodeHeight: 0, // Not used anymore - dynamic sizing
		GPUsPerRow: gpuCols,
		GPUSize:    1,
		Spacing:    1, // Minimal spacing
	}
}

// getMaxGPUsPerNode returns the maximum number of GPUs in any node
func (m *MetricsViewModel) getMaxGPUsPerNode() int {
	max := 0
	for _, node := range m.metrics.Nodes {
		if len(node.GPUs) > max {
			max = len(node.GPUs)
		}
	}
	return max
}

// View renders the metrics visualization
func (m *MetricsViewModel) View() string {
	if m.loading {
		return "Loading metrics..."
	}

	if m.err != nil {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Render(fmt.Sprintf("Error: %v", m.err))
	}

	if len(m.metrics.Nodes) == 0 {
		return "No metrics data available"
	}

	// Calculate layout for current size
	m.calculateLayout()

	// Header content
	header := m.renderMetricsHeader()

	// Main grid content
	grid := m.renderGrid()

	// Bottom content (pinned)
	legend := m.renderLegend()
	controls := m.renderControls()

	// Calculate heights
	headerHeight := strings.Count(header, "\n") + 1
	legendHeight := strings.Count(legend, "\n") + 1
	controlsHeight := strings.Count(controls, "\n") + 1
	bottomHeight := legendHeight + controlsHeight + 1 // +1 for spacing

	// Available height for grid (leave space for header and bottom content)
	availableGridHeight := m.height - headerHeight - bottomHeight - 3 // -3 for spacing

	// Ensure we have minimum space
	if availableGridHeight < 3 {
		availableGridHeight = 3
	}

	// Split grid into lines and ensure it fits
	gridLines := strings.Split(grid, "\n")
	if len(gridLines) > availableGridHeight {
		// Truncate grid if needed
		gridLines = gridLines[:availableGridHeight-1]
		gridLines = append(gridLines, "... (truncated)")
	}

	// Build final layout
	var content strings.Builder

	// Header section
	content.WriteString(header)
	content.WriteString("\n\n")

	// Grid section (fills available space)
	for _, line := range gridLines {
		content.WriteString(line)
		content.WriteString("\n")
	}

	// Fill remaining space to push bottom content down
	currentLines := headerHeight + 2 + len(gridLines) // header + spacing + grid
	remainingLines := m.height - currentLines - bottomHeight
	if remainingLines > 0 {
		content.WriteString(strings.Repeat("\n", remainingLines))
	}

	// Bottom section (pinned)
	content.WriteString(legend)
	content.WriteString("\n")
	content.WriteString(controls)

	return content.String()
}

// renderMetricsHeader renders the header with metric selection
func (m *MetricsViewModel) renderMetricsHeader() string {
	metricInfo := types.GetMetricInfo(m.currentMetric)

	// Current metric with arrows
	prevArrow := "◀"
	nextArrow := "▶"

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))

	header := fmt.Sprintf("%s %s (%s) %s", prevArrow, metricInfo.Name, metricInfo.Unit, nextArrow)

	// Add view mode and time range
	modeStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Padding(0, 2)

	mode := fmt.Sprintf("View: %s | Time: %s", m.viewMode, m.timeRange)

	return headerStyle.Render(header) + modeStyle.Render(mode)
}

// renderGrid renders the main metrics grid with proper horizontal layout
func (m *MetricsViewModel) renderGrid() string {
	var grid strings.Builder

	for row := 0; row < m.gridLayout.Rows; row++ {
		// Collect all nodes for this row
		var nodesInRow []string
		var maxHeight int

		for col := 0; col < m.gridLayout.Columns; col++ {
			nodeIdx := row*m.gridLayout.Columns + col

			if nodeIdx < len(m.metrics.Nodes) {
				node := m.metrics.Nodes[nodeIdx]
				nodeView := m.renderNode(node, nodeIdx == m.selectedNode)
				nodesInRow = append(nodesInRow, nodeView)

				// Calculate height of this node
				nodeHeight := strings.Count(nodeView, "\n") + 1
				if nodeHeight > maxHeight {
					maxHeight = nodeHeight
				}
			}
		}

		// If we have nodes in this row, render them horizontally
		if len(nodesInRow) > 0 {
			// Split each node into lines
			nodeLines := make([][]string, len(nodesInRow))
			for i, nodeView := range nodesInRow {
				nodeLines[i] = strings.Split(nodeView, "\n")
				// Pad shorter nodes to maxHeight
				for len(nodeLines[i]) < maxHeight {
					nodeLines[i] = append(nodeLines[i], "")
				}
			}

			// Render each line horizontally
			for lineIdx := 0; lineIdx < maxHeight; lineIdx++ {
				for nodeIdx, lines := range nodeLines {
					grid.WriteString(lines[lineIdx])
					// Add spacing between nodes (except last)
					if nodeIdx < len(nodeLines)-1 {
						grid.WriteString(" ")
					}
				}
				grid.WriteString("\n")
			}

			// Add spacing between rows (only if not last row with content)
			if row < m.gridLayout.Rows-1 && (row+1)*m.gridLayout.Columns < len(m.metrics.Nodes) {
				grid.WriteString("\n")
			}
		}
	}

	return grid.String()
}

// renderNode renders a single node with its GPUs - compact size
func (m *MetricsViewModel) renderNode(node types.NodeMetrics, selected bool) string {
	nodeStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1)

	if selected {
		nodeStyle = nodeStyle.BorderForeground(lipgloss.Color("86"))
	}

	var content strings.Builder

	// Node name (truncate if too long, but allow natural width)
	nodeName := node.NodeName
	if len(nodeName) > 16 { // Reasonable max width
		nodeName = nodeName[:13] + "..."
	}
	content.WriteString(lipgloss.NewStyle().Bold(true).Render(nodeName))
	content.WriteString("\n")

	// GPU grid
	if node.Error != "" {
		content.WriteString(lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Render("ERROR"))
	} else {
		content.WriteString(m.renderGPUGrid(node.GPUs))
	}

	return nodeStyle.Render(content.String())
}

// renderGPUGrid renders the GPU squares within a node
func (m *MetricsViewModel) renderGPUGrid(gpus []types.GPUMetrics) string {
	if len(gpus) == 0 {
		return "No GPUs"
	}

	var grid strings.Builder
	metricInfo := types.GetMetricInfo(m.currentMetric)

	for i, gpu := range gpus {
		// Get metric value
		value := m.getGPUMetricValue(gpu, m.currentMetric)

		// Convert to color
		color := m.valueToColor(value, metricInfo)

		// Render GPU square with foreground color for better visibility
		gpuSquare := lipgloss.NewStyle().
			Foreground(color).
			Render("██")

		grid.WriteString(gpuSquare)

		// Line break after certain number of GPUs per row
		if (i+1)%m.gridLayout.GPUsPerRow == 0 && i+1 < len(gpus) {
			grid.WriteString("\n")
		}
	}

	return grid.String()
}

// getGPUMetricValue extracts the value for the current metric from GPU metrics
func (m *MetricsViewModel) getGPUMetricValue(gpu types.GPUMetrics, metric types.MetricType) float64 {
	switch metric {
	case types.MetricGPUUtilization:
		return gpu.ComputeUtilization
	case types.MetricMemoryUtilization:
		return gpu.MemoryUtilization
	case types.MetricMemoryUsage:
		return float64(gpu.MemoryUsed) / (1024 * 1024 * 1024) // Convert to GB
	case types.MetricTemperature:
		return gpu.Temperature
	case types.MetricPowerUsage:
		return gpu.PowerUsage
	default:
		return 0
	}
}

// valueToColor converts a metric value to a color
func (m *MetricsViewModel) valueToColor(value float64, metricInfo types.MetricInfo) lipgloss.Color {
	// Normalize value to 0-1 range
	normalized := (value - metricInfo.MinValue) / (metricInfo.MaxValue - metricInfo.MinValue)
	if normalized < 0 {
		normalized = 0
	}
	if normalized > 1 {
		normalized = 1
	}

	// Create a smooth gradient based on normalized value
	// Use a more vibrant color scheme that's more likely to render
	if normalized >= 0.9 {
		return lipgloss.Color("#FF0000") // Bright red for critical
	} else if normalized >= 0.75 {
		return lipgloss.Color("#FF4500") // Orange red
	} else if normalized >= 0.6 {
		return lipgloss.Color("#FFA500") // Orange
	} else if normalized >= 0.45 {
		return lipgloss.Color("#FFD700") // Gold
	} else if normalized >= 0.3 {
		return lipgloss.Color("#ADFF2F") // Green yellow
	} else if normalized >= 0.15 {
		return lipgloss.Color("#00FF00") // Bright green
	} else if normalized >= 0.05 {
		return lipgloss.Color("#00BFFF") // Deep sky blue
	} else {
		return lipgloss.Color("#0000FF") // Blue for idle
	}
}

// renderLegend renders the color legend
func (m *MetricsViewModel) renderLegend() string {
	metricInfo := types.GetMetricInfo(m.currentMetric)

	legendStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1)

	// Create color gradient legend
	var legend strings.Builder
	legend.WriteString(fmt.Sprintf("%.0f%s ", metricInfo.MinValue, metricInfo.Unit))

	// Color gradient bars matching our valueToColor function
	gradientColors := []string{
		"#0000FF", // Blue (idle)
		"#00BFFF", // Deep sky blue
		"#00FF00", // Bright green
		"#ADFF2F", // Green yellow
		"#FFD700", // Gold
		"#FFA500", // Orange
		"#FF4500", // Orange red
		"#FF0000", // Bright red (critical)
	}

	for _, colorHex := range gradientColors {
		legend.WriteString(lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorHex)).
			Render("██"))
	}

	legend.WriteString(fmt.Sprintf(" %.0f%s", metricInfo.MaxValue, metricInfo.Unit))

	return legendStyle.Render(legend.String())
}

// renderControls renders the control help
func (m *MetricsViewModel) renderControls() string {
	controlsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Padding(0, 1)

	controls := "←/→/↑/↓: Navigate | m/M/Tab: Switch metric | Enter: Details | f: Filter | t: Time range | Esc: Main menu | r: Refresh"
	return controlsStyle.Render(controls)
}
