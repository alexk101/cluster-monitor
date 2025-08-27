package testutil

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// DataGenerator provides utilities for generating realistic test data
type DataGenerator struct {
	rand *rand.Rand
}

// NewDataGenerator creates a new data generator with a seeded random source
func NewDataGenerator() *DataGenerator {
	return &DataGenerator{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NewSeededDataGenerator creates a new data generator with a specific seed for reproducible tests
func NewSeededDataGenerator(seed int64) *DataGenerator {
	return &DataGenerator{
		rand: rand.New(rand.NewSource(seed)),
	}
}

// GenerateGPUMetrics generates realistic GPU metrics
func (g *DataGenerator) GenerateGPUMetrics(deviceID int, gpuType string) types.GPUMetrics {
	var name string
	var memoryTotal uint64

	switch gpuType {
	case "AMD":
		names := []string{
			"AMD Instinct MI250X", "AMD Instinct MI210", "AMD Instinct MI100",
			"AMD Radeon VII", "AMD RX 6900 XT", "AMD RX 6800 XT",
		}
		name = names[g.rand.Intn(len(names))]
		memoryTotal = uint64(g.rand.Intn(48)+16) * 1024 * 1024 * 1024 // 16-64 GB
	case "NVIDIA":
		names := []string{
			"NVIDIA A100-SXM4-80GB", "NVIDIA V100-SXM2-32GB", "NVIDIA RTX 3090",
			"NVIDIA RTX 4090", "NVIDIA H100-SXM5-80GB", "NVIDIA L40S",
		}
		name = names[g.rand.Intn(len(names))]
		memoryTotal = uint64(g.rand.Intn(64)+16) * 1024 * 1024 * 1024 // 16-80 GB
	default:
		name = fmt.Sprintf("Generic GPU %d", deviceID)
		memoryTotal = uint64(g.rand.Intn(32)+8) * 1024 * 1024 * 1024 // 8-40 GB
	}

	// Generate realistic utilization patterns
	computeUtil := g.generateUtilization()
	memoryUtil := g.generateUtilization()

	// Memory usage based on utilization
	memoryUsed := uint64(float64(memoryTotal) * memoryUtil / 100.0)

	// Temperature based on utilization (30-90°C)
	baseTemp := 35.0
	tempIncrease := (computeUtil / 100.0) * 55.0
	temperature := baseTemp + tempIncrease + g.rand.Float64()*10 - 5 // ±5°C noise

	// Power usage based on utilization and GPU type
	var basePower, maxPower float64
	switch gpuType {
	case "AMD":
		basePower, maxPower = 50, 560 // AMD Instinct MI250X max
	case "NVIDIA":
		basePower, maxPower = 60, 700 // NVIDIA H100 max
	default:
		basePower, maxPower = 40, 300
	}

	powerUsage := basePower + (computeUtil/100.0)*(maxPower-basePower)
	powerUsage += g.rand.Float64()*20 - 10 // ±10W noise

	return types.GPUMetrics{
		DeviceID:           deviceID,
		Name:               name,
		ComputeUtilization: computeUtil,
		MemoryUtilization:  memoryUtil,
		MemoryUsed:         memoryUsed,
		MemoryTotal:        memoryTotal,
		Temperature:        temperature,
		PowerUsage:         powerUsage,
	}
}

// generateUtilization generates realistic GPU utilization (0-100%)
func (g *DataGenerator) generateUtilization() float64 {
	// Create different utilization patterns
	pattern := g.rand.Intn(4)

	switch pattern {
	case 0: // Idle
		return g.rand.Float64() * 10 // 0-10%
	case 1: // Light load
		return 10 + g.rand.Float64()*30 // 10-40%
	case 2: // Heavy load
		return 60 + g.rand.Float64()*35 // 60-95%
	case 3: // Full load
		return 90 + g.rand.Float64()*10 // 90-100%
	default:
		return g.rand.Float64() * 100
	}
}

// GenerateNodeMetrics generates metrics for a complete node
func (g *DataGenerator) GenerateNodeMetrics(nodeName string, gpuCount int, gpuType string) types.NodeMetrics {
	gpus := make([]types.GPUMetrics, gpuCount)
	for i := 0; i < gpuCount; i++ {
		gpus[i] = g.GenerateGPUMetrics(i, gpuType)
	}

	return types.NodeMetrics{
		NodeName:    nodeName,
		GPUs:        gpus,
		LastUpdated: time.Now(),
		Error:       "", // No error for successful generation
	}
}

// GenerateClusterMetrics generates metrics for an entire cluster
func (g *DataGenerator) GenerateClusterMetrics(jobID uint32, nodeNames []string, gpusPerNode int, gpuType string) types.ClusterMetrics {
	nodes := make([]types.NodeMetrics, len(nodeNames))

	for i, nodeName := range nodeNames {
		nodes[i] = g.GenerateNodeMetrics(nodeName, gpusPerNode, gpuType)
	}

	return types.ClusterMetrics{
		JobID:     jobID,
		Nodes:     nodes,
		UpdatedAt: time.Now(),
	}
}

// GenerateNodeNames generates realistic cluster node names
func (g *DataGenerator) GenerateNodeNames(count int, prefix string) []string {
	names := make([]string, count)
	for i := 0; i < count; i++ {
		names[i] = fmt.Sprintf("%s%03d", prefix, i+1)
	}
	return names
}

// SimulateWorkload modifies GPU metrics to simulate different workload patterns
func (g *DataGenerator) SimulateWorkload(metrics *types.GPUMetrics, workloadType string) {
	switch workloadType {
	case "training":
		// High compute and memory utilization
		metrics.ComputeUtilization = 85 + g.rand.Float64()*15
		metrics.MemoryUtilization = 75 + g.rand.Float64()*20
	case "inference":
		// Moderate compute, variable memory
		metrics.ComputeUtilization = 40 + g.rand.Float64()*40
		metrics.MemoryUtilization = 20 + g.rand.Float64()*60
	case "idle":
		// Low utilization
		metrics.ComputeUtilization = g.rand.Float64() * 5
		metrics.MemoryUtilization = g.rand.Float64() * 10
	case "memory_bound":
		// High memory, moderate compute
		metrics.ComputeUtilization = 30 + g.rand.Float64()*30
		metrics.MemoryUtilization = 80 + g.rand.Float64()*20
	case "compute_bound":
		// High compute, moderate memory
		metrics.ComputeUtilization = 85 + g.rand.Float64()*15
		metrics.MemoryUtilization = 30 + g.rand.Float64()*40
	}

	// Recalculate dependent values
	metrics.MemoryUsed = uint64(float64(metrics.MemoryTotal) * metrics.MemoryUtilization / 100.0)

	// Update temperature based on new utilization
	baseTemp := 35.0
	tempIncrease := (metrics.ComputeUtilization / 100.0) * 55.0
	metrics.Temperature = baseTemp + tempIncrease + g.rand.Float64()*10 - 5
}

// Float64 returns a random float64 in [0.0, 1.0)
func (g *DataGenerator) Float64() float64 {
	return g.rand.Float64()
}
