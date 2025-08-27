package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// ViewState represents the current view state of the application
type ViewState int

const (
	ViewStateMainMenu ViewState = iota
	ViewStateMetrics
	ViewStateDetails
	ViewStateHelp
)

// App is the main TUI application model
type App struct {
	// Core state
	currentView ViewState
	width       int
	height      int

	// Data sources
	jobsProvider    JobsProvider
	metricsProvider MetricsUpdater

	// Sub-models
	mainMenu    *MainMenuModel
	metricsView *MetricsViewModel
	detailsView *DetailsViewModel
	helpView    *HelpViewModel

	// Configuration
	config          types.Config
	refreshInterval time.Duration
	colorScheme     types.ColorScheme

	// State
	selectedJobID uint32
	currentMetric types.MetricType
	viewMode      types.ViewMode
	timeRange     types.TimeRange
	alerts        []types.Alert
	lastUpdate    time.Time
	err           error
}

// JobsProvider defines interface for getting job information
type JobsProvider interface {
	GetUserJobs() ([]types.JobInfo, error)
	GetJobDetails(jobID uint32) (types.JobInfo, error)
}

// NewApp creates a new TUI application
func NewApp(jobsProvider JobsProvider, metricsProvider MetricsUpdater, config types.Config) *App {
	app := &App{
		currentView:     ViewStateMainMenu,
		jobsProvider:    jobsProvider,
		metricsProvider: metricsProvider,
		config:          config,
		refreshInterval: config.RefreshInterval,
		colorScheme:     types.ColorSchemeDefault,
		currentMetric:   types.MetricGPUUtilization,
		viewMode:        types.ViewModeAll,
		timeRange:       types.TimeRangeRealTime,
		alerts:          make([]types.Alert, 0),
	}

	// Initialize sub-models
	app.mainMenu = NewMainMenuModel(jobsProvider)
	app.metricsView = NewMetricsViewModel(metricsProvider)
	app.detailsView = NewDetailsViewModel()
	app.helpView = NewHelpViewModel()

	return app
}

// Messages for the main app
type TickMsg time.Time
type WindowSizeMsg struct{ Width, Height int }
type JobSelectedMsg uint32
type MetricSelectedMsg types.MetricType
type ViewModeMsg types.ViewMode
type ErrorMsg error

// Init initializes the application
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		tea.Tick(a.refreshInterval, func(t time.Time) tea.Msg {
			return TickMsg(t)
		}),
		a.mainMenu.Init(),
	)
}

// Update handles all messages and updates the application state
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, a.handleResize(msg.Width, msg.Height)

	case tea.KeyMsg:
		return a.handleKeyPress(msg)

	case TickMsg:
		return a.handleTick()

	case JobSelectedMsg:
		a.selectedJobID = uint32(msg)
		a.currentView = ViewStateMetrics
		// Get metrics immediately and send to metrics view
		metrics := a.metricsProvider.GetMetrics()
		a.metricsView.jobID = a.selectedJobID
		// Create a metricsDataMsg - this type is defined in metrics_view.go
		updatedMetricsView, _ := a.metricsView.Update(MetricsDataMsg(metrics))
		a.metricsView = updatedMetricsView
		return a, a.metricsView.LoadJob(a.selectedJobID)

	case NodeDetailsMsg:
		// Switch to details view and pass the node details
		a.currentView = ViewStateDetails
		a.detailsView, _ = a.detailsView.Update(msg)
		return a, nil

	case MetricSelectedMsg:
		a.currentMetric = types.MetricType(msg)
		return a, a.metricsView.SetMetric(a.currentMetric)

	case ViewModeMsg:
		a.viewMode = types.ViewMode(msg)
		return a, a.metricsView.SetViewMode(a.viewMode)

	case ErrorMsg:
		a.err = msg

	default:
		// Delegate to current view
		return a.updateCurrentView(msg)
	}

	return a, tea.Batch(cmds...)
}

// handleKeyPress processes global key presses
func (a *App) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		if a.currentView == ViewStateMainMenu {
			return a, tea.Quit
		}

	case "esc":
		return a.handleEscape()

	case "?":
		if a.currentView != ViewStateHelp {
			a.currentView = ViewStateHelp
			return a, nil
		}

	case "r":
		return a.handleRefresh()
	}

	// Let current view handle the key
	return a.updateCurrentView(msg)
}

// handleEscape handles the escape key for navigation
func (a *App) handleEscape() (tea.Model, tea.Cmd) {
	switch a.currentView {
	case ViewStateDetails:
		a.currentView = ViewStateMetrics
	case ViewStateMetrics:
		a.currentView = ViewStateMainMenu
		return a, a.mainMenu.Refresh()
	case ViewStateHelp:
		a.currentView = ViewStateMainMenu
	default:
		return a, tea.Quit
	}
	return a, nil
}

// handleRefresh handles manual refresh requests
func (a *App) handleRefresh() (tea.Model, tea.Cmd) {
	switch a.currentView {
	case ViewStateMainMenu:
		return a, a.mainMenu.Refresh()
	case ViewStateMetrics:
		return a, a.metricsView.Refresh()
	}
	return a, nil
}

// handleTick handles periodic updates
func (a *App) handleTick() (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{
		tea.Tick(a.refreshInterval, func(t time.Time) tea.Msg {
			return TickMsg(t)
		}),
	}

	// Auto-refresh current view
	switch a.currentView {
	case ViewStateMetrics:
		cmds = append(cmds, a.metricsView.Refresh())
	}

	a.lastUpdate = time.Now()
	return a, tea.Batch(cmds...)
}

// handleResize handles terminal resize events
func (a *App) handleResize(width, height int) tea.Cmd {
	var cmds []tea.Cmd

	// Update all sub-models with new dimensions
	cmds = append(cmds, a.mainMenu.SetSize(width, height))
	cmds = append(cmds, a.metricsView.SetSize(width, height))
	cmds = append(cmds, a.detailsView.SetSize(width, height))
	cmds = append(cmds, a.helpView.SetSize(width, height))

	return tea.Batch(cmds...)
}

// updateCurrentView delegates updates to the current view
func (a *App) updateCurrentView(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch a.currentView {
	case ViewStateMainMenu:
		a.mainMenu, cmd = a.mainMenu.Update(msg)
	case ViewStateMetrics:
		a.metricsView, cmd = a.metricsView.Update(msg)
	case ViewStateDetails:
		a.detailsView, cmd = a.detailsView.Update(msg)
	case ViewStateHelp:
		a.helpView, cmd = a.helpView.Update(msg)
	}

	return a, cmd
}

// View renders the current view
func (a *App) View() string {
	if a.width == 0 || a.height == 0 {
		return "Initializing..."
	}

	switch a.currentView {
	case ViewStateMainMenu:
		return a.renderMainMenu()
	case ViewStateMetrics:
		return a.renderMetricsView()
	case ViewStateDetails:
		return a.renderDetailsView()
	case ViewStateHelp:
		return a.renderHelpView()
	default:
		return "Unknown view"
	}
}

// renderMainMenu renders the main menu view
func (a *App) renderMainMenu() string {
	content := a.mainMenu.View()

	// Add global status bar
	statusBar := a.renderStatusBar()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		content,
		statusBar,
	)
}

// renderMetricsView renders the metrics visualization view
func (a *App) renderMetricsView() string {
	content := a.metricsView.View()

	// Add metric selector and status
	header := a.renderMetricsHeader()
	statusBar := a.renderStatusBar()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
		statusBar,
	)
}

// renderDetailsView renders the detailed GPU view
func (a *App) renderDetailsView() string {
	return a.detailsView.View()
}

// renderHelpView renders the help overlay
func (a *App) renderHelpView() string {
	return a.helpView.View()
}

// renderStatusBar renders the global status bar
func (a *App) renderStatusBar() string {
	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	var status string
	if a.err != nil {
		status = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Render("Error: " + a.err.Error())
	} else {
		status = "Last updated: " + a.lastUpdate.Format("15:04:05")
	}

	// Add alerts summary
	if len(a.alerts) > 0 {
		alertCount := lipgloss.NewStyle().
			Foreground(lipgloss.Color("208")).
			Render(" | ⚠ " + fmt.Sprintf("%d alerts", len(a.alerts)))
		status += alertCount
	}

	return statusStyle.Render(status)
}

// renderMetricsHeader renders the header for metrics view
func (a *App) renderMetricsHeader() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(0, 1)

	metricInfo := types.GetMetricInfo(a.currentMetric)
	title := fmt.Sprintf("Job %d: %s", a.selectedJobID, metricInfo.Name)

	return headerStyle.Render(title)
}
