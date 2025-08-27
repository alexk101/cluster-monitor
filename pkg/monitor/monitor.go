package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/gpu"
	"github.com/alexk101/cluster-monitor/pkg/slurm"
	"github.com/alexk101/cluster-monitor/pkg/ssh"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// Monitor manages the monitoring of GPU metrics across cluster nodes
type Monitor struct {
	jobID       uint32
	nodes       []string
	metrics     types.ClusterMetrics
	config      types.Config
	slurmClient *slurm.Client
	sshClient   *ssh.Client
	gpuManager  *gpu.Manager
	mutex       sync.RWMutex
}

// NewMonitor creates a new GPU monitor instance
func NewMonitor(jobID uint32, config types.Config, gpuManager *gpu.Manager) *Monitor {
	return &Monitor{
		jobID:       jobID,
		config:      config,
		slurmClient: slurm.NewClient(),
		sshClient:   ssh.NewClient(config),
		gpuManager:  gpuManager,
		metrics: types.ClusterMetrics{
			JobID: jobID,
			Nodes: make([]types.NodeMetrics, 0),
		},
	}
}

// GetJobNodes retrieves the list of nodes allocated to the job
func (m *Monitor) GetJobNodes() ([]string, error) {
	nodes, err := m.slurmClient.GetJobNodes(m.jobID)
	if err != nil {
		return nil, err
	}

	m.nodes = nodes
	return nodes, nil
}

// UpdateMetrics collects metrics from all nodes in parallel
func (m *Monitor) UpdateMetrics(ctx context.Context) error {
	if len(m.nodes) == 0 {
		nodes, err := m.GetJobNodes()
		if err != nil {
			return err
		}
		m.nodes = nodes
	}

	// Collect metrics from all nodes concurrently
	var wg sync.WaitGroup
	nodeMetrics := make([]types.NodeMetrics, len(m.nodes))

	for i, node := range m.nodes {
		wg.Add(1)
		go func(idx int, nodeName string) {
			defer wg.Done()
			nodeMetrics[idx] = m.collectGPUMetrics(ctx, nodeName)
		}(i, node)
	}

	// Wait for all goroutines to complete or context to be cancelled
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// All goroutines completed successfully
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

// collectGPUMetrics collects GPU metrics from a single node
func (m *Monitor) collectGPUMetrics(ctx context.Context, nodeName string) types.NodeMetrics {
	// Create SSH executor function for this node
	sshExecutor := func(node, command string) (string, error) {
		return m.sshClient.ExecuteCommand(node, command)
	}

	// Use the GPU manager to collect metrics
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

	// Return a copy to avoid race conditions
	metricsCopy := m.metrics
	metricsCopy.Nodes = make([]types.NodeMetrics, len(m.metrics.Nodes))
	copy(metricsCopy.Nodes, m.metrics.Nodes)

	return metricsCopy
}
