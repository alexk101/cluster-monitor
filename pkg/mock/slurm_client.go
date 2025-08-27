package mock

import (
	"fmt"

	"github.com/alexk101/cluster-monitor/pkg/testutil"
)

// SlurmClient is a mock Slurm client for testing without Slurm installation
type SlurmClient struct {
	jobs       map[uint32][]string // jobID -> node list
	dataGen    *testutil.DataGenerator
	nodePrefix string
}

// NewMockSlurmClient creates a new mock Slurm client
func NewMockSlurmClient() *SlurmClient {
	dataGen := testutil.NewDataGenerator()

	client := &SlurmClient{
		jobs:       make(map[uint32][]string),
		dataGen:    dataGen,
		nodePrefix: "frontier",
	}

	// Pre-populate with some realistic job allocations
	client.addMockJob(12345, 4, "frontier") // 4 nodes
	client.addMockJob(67890, 8, "frontier") // 8 nodes
	client.addMockJob(11111, 2, "frontier") // 2 nodes
	client.addMockJob(22222, 16, "compute") // 16 nodes, different prefix

	return client
}

// addMockJob adds a mock job with specified node count
func (m *SlurmClient) addMockJob(jobID uint32, nodeCount int, prefix string) {
	nodes := m.dataGen.GenerateNodeNames(nodeCount, prefix)
	m.jobs[jobID] = nodes
}

// GetJobNodes returns the mock node list for a job
func (m *SlurmClient) GetJobNodes(jobID uint32) ([]string, error) {
	nodes, exists := m.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job %d not found", jobID)
	}

	return nodes, nil
}

// AddJob adds a new mock job (useful for testing)
func (m *SlurmClient) AddJob(jobID uint32, nodes []string) {
	m.jobs[jobID] = nodes
}

// RemoveJob removes a mock job (useful for testing)
func (m *SlurmClient) RemoveJob(jobID uint32) {
	delete(m.jobs, jobID)
}

// ListJobs returns all mock job IDs
func (m *SlurmClient) ListJobs() []uint32 {
	jobs := make([]uint32, 0, len(m.jobs))
	for jobID := range m.jobs {
		jobs = append(jobs, jobID)
	}
	return jobs
}

// SetNodePrefix sets the prefix used for generating node names
func (m *SlurmClient) SetNodePrefix(prefix string) {
	m.nodePrefix = prefix
}
