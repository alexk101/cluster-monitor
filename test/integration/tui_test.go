package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/alexk101/cluster-monitor/pkg/mock"
	"github.com/alexk101/cluster-monitor/pkg/tui"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

func TestTUI_WithMockData(t *testing.T) {
	config := types.DefaultConfig()
	config.RefreshInterval = 100 * time.Millisecond // Fast refresh for testing

	// Create mock monitor
	monitor := mock.NewMockMonitor(12345, config)

	// Initialize with some data
	ctx := context.Background()
	err := monitor.UpdateMetrics(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize mock data: %v", err)
	}

	// Create TUI model
	model := tui.NewModel(monitor, config.RefreshInterval)

	// Test initial state
	if model.Init() == nil {
		t.Error("Expected Init() to return a command")
	}

	// Simulate receiving metrics update message
	metrics := monitor.GetMetrics()
	updatedModel, _ := model.Update(tui.MetricsMsg(metrics))
	model = updatedModel.(tui.Model)

	// Test view rendering after metrics update
	view := model.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	// Check that view contains expected elements
	expectedStrings := []string{
		"GPU Cluster Monitor",
		"Job 12345",
		"Controls:",
		"q: Quit",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(view, expected) {
			t.Errorf("Expected view to contain '%s', but it didn't.\nView: %s", expected, view)
		}
	}
}

func TestTUI_KeyHandling(t *testing.T) {
	config := types.DefaultConfig()
	monitor := mock.NewMockMonitor(12345, config)

	// Initialize with data
	ctx := context.Background()
	err := monitor.UpdateMetrics(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize mock data: %v", err)
	}

	model := tui.NewModel(monitor, config.RefreshInterval)

	// Test quit key
	updatedModel, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Error("Expected quit command")
	}

	// Verify model is updated but not changed structurally for quit
	if updatedModel == nil {
		t.Error("Expected updated model")
	}

	// Test navigation keys
	testKeys := []string{"up", "down", "left", "right", "j", "k", "h", "l"}

	for _, key := range testKeys {
		_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		// Navigation keys shouldn't produce commands
		if cmd != nil && key != "r" {
			t.Errorf("Navigation key '%s' should not produce a command", key)
		}
	}

	// Test refresh key
	_, cmd = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if cmd == nil {
		t.Error("Refresh key should produce a command")
	}
}

func TestTUI_UpdateCycle(t *testing.T) {
	config := types.DefaultConfig()
	monitor := mock.NewMockMonitor(12345, config)

	// Initialize monitor with data
	ctx := context.Background()
	err := monitor.UpdateMetrics(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize mock data: %v", err)
	}

	model := tui.NewModel(monitor, config.RefreshInterval)

	// Simulate update message
	metrics := monitor.GetMetrics()
	updatedModel, _ := model.Update(tui.MetricsMsg(metrics))

	// MetricsMsg doesn't produce a command directly - it's handled internally
	// Check that model state was updated
	tuiModel := updatedModel.(tui.Model)
	view := tuiModel.View()

	if !strings.Contains(view, "Job 12345") {
		t.Error("Expected view to show job ID after metrics update")
	}
}

func TestTUI_ErrorHandling(t *testing.T) {
	config := types.DefaultConfig()
	monitor := mock.NewConfigurableMockMonitor(12345, config, "unstable")

	model := tui.NewModel(monitor, config.RefreshInterval)

	// Simulate error message
	testError := &testError{msg: "Test error message"}
	updatedModel, _ := model.Update(tui.ErrMsg(testError))

	tuiModel := updatedModel.(tui.Model)
	view := tuiModel.View()

	if !strings.Contains(view, "Error") {
		t.Error("Expected view to show error message")
	}

	if !strings.Contains(view, "Test error message") {
		t.Error("Expected view to show specific error message")
	}
}

func TestTUI_MultipleScenarios(t *testing.T) {
	scenarios := []struct {
		name     string
		scenario string
	}{
		{"Frontier", "frontier"},
		{"Mixed Cluster", "mixed_cluster"},
		{"Large Job", "large_job"},
	}

	config := types.DefaultConfig()

	for _, test := range scenarios {
		t.Run(test.name, func(t *testing.T) {
			monitor := mock.NewConfigurableMockMonitor(12345, config, test.scenario)

			// Initialize data
			ctx := context.Background()
			err := monitor.UpdateMetrics(ctx)
			if err != nil {
				t.Fatalf("Failed to initialize data for scenario %s: %v", test.scenario, err)
			}

			model := tui.NewModel(monitor, config.RefreshInterval)

			// Simulate metrics update
			metrics := monitor.GetMetrics()
			updatedModel, _ := model.Update(tui.MetricsMsg(metrics))
			model = updatedModel.(tui.Model)

			// Test that view renders without errors
			view := model.View()
			if view == "" {
				t.Errorf("Expected non-empty view for scenario %s", test.scenario)
			}

			// Check for expected content
			if !strings.Contains(view, "GPU Cluster Monitor") {
				t.Errorf("Expected header in view for scenario %s", test.scenario)
			}

			// Verify nodes are shown
			if len(metrics.Nodes) > 0 {
				// Should show at least one node
				nodeFound := false
				for _, node := range metrics.Nodes {
					if strings.Contains(view, node.NodeName) {
						nodeFound = true
						break
					}
				}
				if !nodeFound {
					t.Errorf("Expected to find at least one node in view for scenario %s. View: %s", test.scenario, view)
				}
			}
		})
	}
}

// Helper type for testing error messages
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

// Benchmark TUI rendering performance
func BenchmarkTUI_ViewRendering(b *testing.B) {
	config := types.DefaultConfig()
	monitor := mock.NewConfigurableMockMonitor(12345, config, "large_job")

	// Initialize with data
	ctx := context.Background()
	monitor.UpdateMetrics(ctx)

	model := tui.NewModel(monitor, config.RefreshInterval)

	// Update model with metrics
	metrics := monitor.GetMetrics()
	updatedModel, _ := model.Update(tui.MetricsMsg(metrics))
	model = updatedModel.(tui.Model)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		model.View()
	}
}
