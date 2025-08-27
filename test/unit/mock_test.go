package unit

import (
	"context"
	"testing"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/mock"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

func TestMockGPUProvider_AMD(t *testing.T) {
	provider := mock.NewMockAMDProvider()

	if provider.GetName() != "MockAMD" {
		t.Errorf("Expected name 'MockAMD', got %s", provider.GetName())
	}

	// Test availability check
	ctx := context.Background()
	sshExecutor := func(node, command string) (string, error) {
		return "available", nil
	}

	if !provider.IsAvailable(ctx, "frontier001", sshExecutor) {
		t.Error("MockAMD provider should be available on frontier nodes")
	}
}

func TestMockGPUProvider_NVIDIA(t *testing.T) {
	provider := mock.NewMockNVIDIAProvider()

	if provider.GetName() != "MockNVIDIA" {
		t.Errorf("Expected name 'MockNVIDIA', got %s", provider.GetName())
	}

	// Test availability check
	ctx := context.Background()
	sshExecutor := func(node, command string) (string, error) {
		return "available", nil
	}

	// NVIDIA should not be available on frontier nodes
	if provider.IsAvailable(ctx, "frontier001", sshExecutor) {
		t.Error("MockNVIDIA provider should not be available on frontier nodes")
	}

	// But should be available on nvidia nodes
	if !provider.IsAvailable(ctx, "nvidia001", sshExecutor) {
		t.Error("MockNVIDIA provider should be available on nvidia nodes")
	}
}

func TestMockGPUProvider_CollectMetrics(t *testing.T) {
	provider := mock.NewMockAMDProvider()
	ctx := context.Background()

	sshExecutor := func(node, command string) (string, error) {
		return "mock response", nil
	}

	metrics, err := provider.CollectMetrics(ctx, "test-node", sshExecutor)
	if err != nil {
		t.Fatalf("CollectMetrics failed: %v", err)
	}

	if metrics.NodeName != "test-node" {
		t.Errorf("Expected NodeName 'test-node', got %s", metrics.NodeName)
	}

	if len(metrics.GPUs) == 0 {
		t.Error("Expected some GPUs in metrics")
	}

	// Check that timestamps are recent
	if time.Since(metrics.LastUpdated) > time.Minute {
		t.Error("LastUpdated timestamp should be recent")
	}
}

func TestMockSlurmClient(t *testing.T) {
	client := mock.NewMockSlurmClient()

	// Test getting nodes for existing job
	nodes, err := client.GetJobNodes(12345)
	if err != nil {
		t.Fatalf("GetJobNodes failed: %v", err)
	}

	if len(nodes) == 0 {
		t.Error("Expected some nodes for job 12345")
	}

	// Test getting nodes for non-existent job
	_, err = client.GetJobNodes(99999)
	if err == nil {
		t.Error("Expected error for non-existent job")
	}

	// Test adding and removing jobs
	testNodes := []string{"test001", "test002"}
	client.AddJob(55555, testNodes)

	retrievedNodes, err := client.GetJobNodes(55555)
	if err != nil {
		t.Fatalf("Failed to get added job: %v", err)
	}

	if len(retrievedNodes) != len(testNodes) {
		t.Errorf("Expected %d nodes, got %d", len(testNodes), len(retrievedNodes))
	}

	client.RemoveJob(55555)
	_, err = client.GetJobNodes(55555)
	if err == nil {
		t.Error("Expected error after removing job")
	}
}

func TestMockSSHClient(t *testing.T) {
	config := types.DefaultConfig()
	client := mock.NewMockSSHClient(config)

	// Test AMD-SMI command
	output, err := client.ExecuteCommand("frontier001", "amd-smi metric --json")
	if err != nil {
		t.Fatalf("AMD-SMI command failed: %v", err)
	}

	if output == "" {
		t.Error("Expected non-empty output from AMD-SMI command")
	}

	// Test NVIDIA-SMI command
	output, err = client.ExecuteCommand("nvidia001", "nvidia-smi --query-gpu=index,name --format=csv")
	if err != nil {
		t.Fatalf("NVIDIA-SMI command failed: %v", err)
	}

	if output == "" {
		t.Error("Expected non-empty output from NVIDIA-SMI command")
	}

	// Test command availability check
	output, err = client.ExecuteCommand("frontier001", "command -v amd-smi > /dev/null 2>&1 && echo 'available' || echo 'not available'")
	if err != nil {
		t.Fatalf("Command check failed: %v", err)
	}

	if output != "available" {
		t.Errorf("Expected 'available', got %s", output)
	}

	// Test custom responses
	client.SetCustomResponse("test-command", "test-response")
	output, err = client.ExecuteCommand("any-node", "test-command")
	if err != nil {
		t.Fatalf("Custom response command failed: %v", err)
	}

	if output != "test-response" {
		t.Errorf("Expected 'test-response', got %s", output)
	}
}

func TestMockSSHClient_FailureSimulation(t *testing.T) {
	config := types.DefaultConfig()
	client := mock.NewMockSSHClient(config)

	// Set 100% failure rate
	client.SetFailureRate(1.0)

	_, err := client.ExecuteCommand("any-node", "any-command")
	if err == nil {
		t.Error("Expected error with 100% failure rate")
	}

	// Set 0% failure rate
	client.SetFailureRate(0.0)

	_, err = client.ExecuteCommand("any-node", "any-command")
	if err != nil {
		t.Errorf("Unexpected error with 0%% failure rate: %v", err)
	}
}

func TestMockMonitor(t *testing.T) {
	config := types.DefaultConfig()
	config.RefreshInterval = 100 * time.Millisecond // Fast refresh for testing

	monitor := mock.NewMockMonitor(12345, config)

	// Test getting job nodes
	nodes, err := monitor.GetJobNodes()
	if err != nil {
		t.Fatalf("GetJobNodes failed: %v", err)
	}

	if len(nodes) == 0 {
		t.Error("Expected some nodes")
	}

	// Test updating metrics
	ctx := context.Background()
	err = monitor.UpdateMetrics(ctx)
	if err != nil {
		t.Fatalf("UpdateMetrics failed: %v", err)
	}

	// Test getting metrics
	metrics := monitor.GetMetrics()
	if metrics.JobID != 12345 {
		t.Errorf("Expected JobID 12345, got %d", metrics.JobID)
	}

	if len(metrics.Nodes) != len(nodes) {
		t.Errorf("Expected %d nodes in metrics, got %d", len(nodes), len(metrics.Nodes))
	}
}

func TestMockMonitor_Scenarios(t *testing.T) {
	config := types.DefaultConfig()

	scenarios := []string{"frontier", "mixed_cluster", "large_job", "unstable"}

	for _, scenario := range scenarios {
		t.Run(scenario, func(t *testing.T) {
			monitor := mock.NewConfigurableMockMonitor(12345, config, scenario)

			nodes, err := monitor.GetJobNodes()
			if err != nil {
				t.Fatalf("GetJobNodes failed for scenario %s: %v", scenario, err)
			}

			if len(nodes) == 0 {
				t.Errorf("Expected some nodes for scenario %s", scenario)
			}

			ctx := context.Background()
			err = monitor.UpdateMetrics(ctx)
			if err != nil && scenario != "unstable" {
				t.Fatalf("UpdateMetrics failed for scenario %s: %v", scenario, err)
			}

			// For unstable scenario, we expect some failures but not complete failure
			if scenario == "unstable" && err != nil {
				t.Logf("Expected some failures in unstable scenario: %v", err)
			}
		})
	}
}
