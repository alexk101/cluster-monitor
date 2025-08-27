package mock

import (
	"context"
	"sync"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/gpu"
	"github.com/alexk101/cluster-monitor/pkg/testutil"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// Monitor is a mock monitor for testing and development
type Monitor struct {
	jobID       uint32
	nodes       []string
	metrics     types.ClusterMetrics
	config      types.Config
	slurmClient *SlurmClient
	sshClient   *SSHClient
	gpuManager  *gpu.Manager
	dataGen     *testutil.DataGenerator
	mutex       sync.RWMutex
}

// NewMockMonitor creates a new mock monitor with realistic data
func NewMockMonitor(jobID uint32, config types.Config) *Monitor {
	// Create mock clients
	slurmClient := NewMockSlurmClient()
	sshClient := NewMockSSHClient(config)

	// Create GPU manager with mock providers
	gpuManager := gpu.NewManager()
	gpuManager.RegisterProvider(NewMockAMDProvider())
	gpuManager.RegisterProvider(NewMockNVIDIAProvider())

	return &Monitor{
		jobID:       jobID,
		config:      config,
		slurmClient: slurmClient,
		sshClient:   sshClient,
		gpuManager:  gpuManager,
		dataGen:     testutil.NewDataGenerator(),
		metrics: types.ClusterMetrics{
			JobID: jobID,
			Nodes: make([]types.NodeMetrics, 0),
		},
	}
}

// NewConfigurableMockMonitor creates a mock monitor with specific scenarios
func NewConfigurableMockMonitor(jobID uint32, config types.Config, scenario string) *Monitor {
	monitor := NewMockMonitor(jobID, config)

	// Configure different scenarios
	switch scenario {
	case "frontier":
		// Simulate Frontier supercomputer
		nodes := []string{"frontier001", "frontier002", "frontier003", "frontier004"}
		monitor.slurmClient.AddJob(jobID, nodes)
		monitor.nodes = nodes

	case "mixed_cluster":
		// Simulate mixed AMD/NVIDIA cluster
		nodes := []string{"amd001", "amd002", "nvidia001", "nvidia002"}
		monitor.slurmClient.AddJob(jobID, nodes)
		monitor.nodes = nodes

	case "large_job":
		// Simulate large allocation
		nodes := monitor.dataGen.GenerateNodeNames(16, "compute")
		monitor.slurmClient.AddJob(jobID, nodes)
		monitor.nodes = nodes

	case "large32":
		// Simulate very large 32-node allocation
		nodes := monitor.dataGen.GenerateNodeNames(32, "frontier")
		monitor.slurmClient.AddJob(jobID, nodes)
		monitor.nodes = nodes

	case "unstable":
		// Simulate unstable connections
		monitor.sshClient.SetFailureRate(0.2) // 20% failure rate

	default:
		// Default: small job
		nodes := []string{"node001", "node002"}
		monitor.slurmClient.AddJob(jobID, nodes)
		monitor.nodes = nodes
	}

	return monitor
}

// GetJobNodes returns the mock node list
func (m *Monitor) GetJobNodes() ([]string, error) {
	nodes, err := m.slurmClient.GetJobNodes(m.jobID)
	if err != nil {
		return nil, err
	}

	m.nodes = nodes
	return nodes, nil
}

// UpdateMetrics generates new mock metrics
func (m *Monitor) UpdateMetrics(ctx context.Context) error {
	if len(m.nodes) == 0 {
		nodes, err := m.GetJobNodes()
		if err != nil {
			return err
		}
		m.nodes = nodes
	}

	// Collect metrics from all nodes concurrently (just like real monitor)
	var wg sync.WaitGroup
	nodeMetrics := make([]types.NodeMetrics, len(m.nodes))

	for i, node := range m.nodes {
		wg.Add(1)
		go func(idx int, nodeName string) {
			defer wg.Done()
			nodeMetrics[idx] = m.collectGPUMetrics(ctx, nodeName)
		}(i, node)
	}

	// Wait for all goroutines to complete
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// All goroutines completed
	case <-ctx.Done():
		return ctx.Err()
	}

	// Update the metrics
	m.mutex.Lock()
	m.metrics.Nodes = nodeMetrics
	m.metrics.UpdatedAt = time.Now()
	m.mutex.Unlock()

	return nil
}

// collectGPUMetrics generates mock GPU metrics for a node
func (m *Monitor) collectGPUMetrics(ctx context.Context, nodeName string) types.NodeMetrics {
	// Create SSH executor function
	sshExecutor := func(node, command string) (string, error) {
		return m.sshClient.ExecuteCommand(node, command)
	}

	// Use the GPU manager to collect mock metrics
	nodeMetrics, err := m.gpuManager.CollectMetrics(ctx, nodeName, sshExecutor)
	if err != nil {
		nodeMetrics.Error = err.Error()
	}

	return nodeMetrics
}

// GetMetrics returns a copy of the current metrics
func (m *Monitor) GetMetrics() types.ClusterMetrics {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// If we don't have any metrics yet, generate some initial data
	if len(m.metrics.Nodes) == 0 {
		m.mutex.RUnlock()
		// Generate initial metrics
		ctx := context.Background()
		m.UpdateMetrics(ctx)
		m.mutex.RLock()
	}

	// Return a copy to avoid race conditions
	metricsCopy := m.metrics
	metricsCopy.Nodes = make([]types.NodeMetrics, len(m.metrics.Nodes))
	copy(metricsCopy.Nodes, m.metrics.Nodes)

	return metricsCopy
}

// SetSSHFailureRate sets the SSH failure rate for testing
func (m *Monitor) SetSSHFailureRate(rate float64) {
	m.sshClient.SetFailureRate(rate)
}

// AddNode adds a node to the current job (useful for testing)
func (m *Monitor) AddNode(nodeName string) {
	m.nodes = append(m.nodes, nodeName)
	currentNodes, _ := m.slurmClient.GetJobNodes(m.jobID)
	currentNodes = append(currentNodes, nodeName)
	m.slurmClient.AddJob(m.jobID, currentNodes)
}
