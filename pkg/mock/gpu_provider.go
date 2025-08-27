package mock

import (
	"context"
	"fmt"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/gpu"
	"github.com/alexk101/cluster-monitor/pkg/testutil"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// GPUProvider is a mock GPU provider for testing and development
type GPUProvider struct {
	name         string
	gpuType      string
	dataGen      *testutil.DataGenerator
	gpusPerNode  int
	workloadType string
	failureRate  float64 // 0.0 = never fail, 1.0 = always fail
}

// NewMockAMDProvider creates a mock AMD GPU provider
func NewMockAMDProvider() gpu.Provider {
	return &GPUProvider{
		name:         "MockAMD",
		gpuType:      "AMD",
		dataGen:      testutil.NewDataGenerator(),
		gpusPerNode:  8, // Typical for Frontier nodes
		workloadType: "mixed",
		failureRate:  0.0,
	}
}

// NewMockNVIDIAProvider creates a mock NVIDIA GPU provider
func NewMockNVIDIAProvider() gpu.Provider {
	return &GPUProvider{
		name:         "MockNVIDIA",
		gpuType:      "NVIDIA",
		dataGen:      testutil.NewDataGenerator(),
		gpusPerNode:  4, // Typical for many NVIDIA setups
		workloadType: "mixed",
		failureRate:  0.0,
	}
}

// NewConfigurableMockProvider creates a mock provider with custom configuration
func NewConfigurableMockProvider(name, gpuType string, gpusPerNode int, workloadType string, failureRate float64) gpu.Provider {
	return &GPUProvider{
		name:         name,
		gpuType:      gpuType,
		dataGen:      testutil.NewDataGenerator(),
		gpusPerNode:  gpusPerNode,
		workloadType: workloadType,
		failureRate:  failureRate,
	}
}

// GetName returns the name of this mock provider
func (m *GPUProvider) GetName() string {
	return m.name
}

// IsAvailable always returns true for mock providers
func (m *GPUProvider) IsAvailable(ctx context.Context, nodeName string, sshExecutor gpu.SSHExecutor) bool {
	// Simulate some nodes not having this GPU type
	if m.gpuType == "NVIDIA" && nodeName == "frontier001" {
		return false // Frontier doesn't have NVIDIA GPUs
	}
	return true
}

// CollectMetrics generates mock GPU metrics
func (m *GPUProvider) CollectMetrics(ctx context.Context, nodeName string, sshExecutor gpu.SSHExecutor) (types.NodeMetrics, error) {
	// Simulate network/command failures
	if m.dataGen.Float64() < m.failureRate {
		return types.NodeMetrics{
			NodeName:    nodeName,
			GPUs:        make([]types.GPUMetrics, 0),
			LastUpdated: time.Now(),
			Error:       fmt.Sprintf("Mock failure: connection timeout to %s", nodeName),
		}, nil
	}

	// Generate base metrics
	nodeMetrics := m.dataGen.GenerateNodeMetrics(nodeName, m.gpusPerNode, m.gpuType)

	// Apply workload simulation to each GPU
	for i := range nodeMetrics.GPUs {
		m.dataGen.SimulateWorkload(&nodeMetrics.GPUs[i], m.workloadType)
	}

	return nodeMetrics, nil
}

// SetWorkloadType changes the workload simulation type
func (m *GPUProvider) SetWorkloadType(workloadType string) {
	m.workloadType = workloadType
}

// SetFailureRate sets the probability of simulated failures
func (m *GPUProvider) SetFailureRate(rate float64) {
	m.failureRate = rate
}

// SetGPUsPerNode sets the number of GPUs to simulate per node
func (m *GPUProvider) SetGPUsPerNode(count int) {
	m.gpusPerNode = count
}
