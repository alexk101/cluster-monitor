package unit

import (
	"fmt"
	"testing"

	"github.com/alexk101/cluster-monitor/pkg/testutil"
)

func TestDataGenerator_GenerateGPUMetrics(t *testing.T) {
	dataGen := testutil.NewSeededDataGenerator(42) // Use seed for reproducible tests

	tests := []struct {
		name     string
		deviceID int
		gpuType  string
	}{
		{"AMD GPU", 0, "AMD"},
		{"NVIDIA GPU", 1, "NVIDIA"},
		{"Generic GPU", 2, "Generic"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics := dataGen.GenerateGPUMetrics(tt.deviceID, tt.gpuType)

			// Test basic properties
			if metrics.DeviceID != tt.deviceID {
				t.Errorf("Expected DeviceID %d, got %d", tt.deviceID, metrics.DeviceID)
			}

			if metrics.Name == "" {
				t.Error("GPU name should not be empty")
			}

			// Test value ranges
			if metrics.ComputeUtilization < 0 || metrics.ComputeUtilization > 100 {
				t.Errorf("ComputeUtilization out of range: %f", metrics.ComputeUtilization)
			}

			if metrics.MemoryUtilization < 0 || metrics.MemoryUtilization > 100 {
				t.Errorf("MemoryUtilization out of range: %f", metrics.MemoryUtilization)
			}

			if metrics.Temperature < 0 || metrics.Temperature > 120 {
				t.Errorf("Temperature out of realistic range: %f", metrics.Temperature)
			}

			if metrics.PowerUsage < 0 || metrics.PowerUsage > 1000 {
				t.Errorf("PowerUsage out of realistic range: %f", metrics.PowerUsage)
			}

			if metrics.MemoryUsed > metrics.MemoryTotal {
				t.Errorf("MemoryUsed (%d) should not exceed MemoryTotal (%d)",
					metrics.MemoryUsed, metrics.MemoryTotal)
			}
		})
	}
}

func TestDataGenerator_GenerateNodeMetrics(t *testing.T) {
	dataGen := testutil.NewSeededDataGenerator(42)

	nodeName := "test-node-001"
	gpuCount := 4
	gpuType := "AMD"

	nodeMetrics := dataGen.GenerateNodeMetrics(nodeName, gpuCount, gpuType)

	if nodeMetrics.NodeName != nodeName {
		t.Errorf("Expected NodeName %s, got %s", nodeName, nodeMetrics.NodeName)
	}

	if len(nodeMetrics.GPUs) != gpuCount {
		t.Errorf("Expected %d GPUs, got %d", gpuCount, len(nodeMetrics.GPUs))
	}

	if nodeMetrics.Error != "" {
		t.Errorf("Expected no error, got: %s", nodeMetrics.Error)
	}

	// Check that GPUs have sequential device IDs
	for i, gpu := range nodeMetrics.GPUs {
		if gpu.DeviceID != i {
			t.Errorf("Expected GPU %d to have DeviceID %d, got %d", i, i, gpu.DeviceID)
		}
	}
}

func TestDataGenerator_GenerateClusterMetrics(t *testing.T) {
	dataGen := testutil.NewSeededDataGenerator(42)

	jobID := uint32(12345)
	nodeNames := []string{"node001", "node002", "node003"}
	gpusPerNode := 2
	gpuType := "NVIDIA"

	clusterMetrics := dataGen.GenerateClusterMetrics(jobID, nodeNames, gpusPerNode, gpuType)

	if clusterMetrics.JobID != jobID {
		t.Errorf("Expected JobID %d, got %d", jobID, clusterMetrics.JobID)
	}

	if len(clusterMetrics.Nodes) != len(nodeNames) {
		t.Errorf("Expected %d nodes, got %d", len(nodeNames), len(clusterMetrics.Nodes))
	}

	for i, node := range clusterMetrics.Nodes {
		expectedName := nodeNames[i]
		if node.NodeName != expectedName {
			t.Errorf("Expected node name %s, got %s", expectedName, node.NodeName)
		}

		if len(node.GPUs) != gpusPerNode {
			t.Errorf("Expected %d GPUs per node, got %d", gpusPerNode, len(node.GPUs))
		}
	}
}

func TestDataGenerator_SimulateWorkload(t *testing.T) {
	dataGen := testutil.NewSeededDataGenerator(42)

	tests := []struct {
		name         string
		workloadType string
		expectHigh   bool // Whether to expect high utilization
	}{
		{"Training workload", "training", true},
		{"Inference workload", "inference", false},
		{"Idle workload", "idle", false},
		{"Memory bound", "memory_bound", false},
		{"Compute bound", "compute_bound", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics := dataGen.GenerateGPUMetrics(0, "AMD")
			originalCompute := metrics.ComputeUtilization

			dataGen.SimulateWorkload(&metrics, tt.workloadType)

			// Check that workload simulation affected the metrics
			if metrics.ComputeUtilization == originalCompute {
				t.Error("SimulateWorkload should modify ComputeUtilization")
			}

			// Test workload-specific expectations
			switch tt.workloadType {
			case "training":
				if metrics.ComputeUtilization < 80 {
					t.Errorf("Training workload should have high compute utilization, got %f",
						metrics.ComputeUtilization)
				}
			case "idle":
				if metrics.ComputeUtilization > 10 {
					t.Errorf("Idle workload should have low compute utilization, got %f",
						metrics.ComputeUtilization)
				}
			}
		})
	}
}

func TestDataGenerator_GenerateNodeNames(t *testing.T) {
	dataGen := testutil.NewDataGenerator()

	count := 5
	prefix := "frontier"

	names := dataGen.GenerateNodeNames(count, prefix)

	if len(names) != count {
		t.Errorf("Expected %d names, got %d", count, len(names))
	}

	// Check format and uniqueness
	seen := make(map[string]bool)
	for i, name := range names {
		expectedName := "frontier001"
		if i > 0 {
			expectedName = "frontier" + fmt.Sprintf("%03d", i+1)
		}

		if name != expectedName {
			t.Errorf("Expected name %s, got %s", expectedName, name)
		}

		if seen[name] {
			t.Errorf("Duplicate name found: %s", name)
		}
		seen[name] = true
	}
}
