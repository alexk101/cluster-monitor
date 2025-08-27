package mock

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alexk101/cluster-monitor/pkg/testutil"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// SSHClient is a mock SSH client for testing without actual SSH connections
type SSHClient struct {
	config      types.Config
	dataGen     *testutil.DataGenerator
	failureRate float64
	responses   map[string]string // command -> response mapping for custom responses
}

// NewMockSSHClient creates a new mock SSH client
func NewMockSSHClient(config types.Config) *SSHClient {
	return &SSHClient{
		config:      config,
		dataGen:     testutil.NewDataGenerator(),
		failureRate: 0.0,
		responses:   make(map[string]string),
	}
}

// ExecuteCommand simulates SSH command execution
func (m *SSHClient) ExecuteCommand(node, command string) (string, error) {
	// Simulate network failures
	if m.dataGen.Float64() < m.failureRate {
		return "", fmt.Errorf("mock SSH failure: connection timeout to %s", node)
	}

	// Check for custom responses first
	if response, exists := m.responses[command]; exists {
		return response, nil
	}

	// Handle different command types (check for command -v first, as it's more specific)
	switch {
	case strings.Contains(command, "command -v amd-smi"):
		return m.handleCommandCheck("amd-smi", node)
	case strings.Contains(command, "command -v nvidia-smi"):
		return m.handleCommandCheck("nvidia-smi", node)
	case strings.Contains(command, "amd-smi"):
		return m.handleAMDSMICommand(node, command)
	case strings.Contains(command, "nvidia-smi"):
		return m.handleNVIDIASMICommand(node, command)
	default:
		return fmt.Sprintf("mock response for: %s", command), nil
	}
}

// handleAMDSMICommand simulates amd-smi command output
func (m *SSHClient) handleAMDSMICommand(node, command string) (string, error) {
	// Generate mock GPU data
	gpusPerNode := 8 // Typical for Frontier
	gpus := make([]map[string]interface{}, gpusPerNode)

	for i := 0; i < gpusPerNode; i++ {
		metrics := m.dataGen.GenerateGPUMetrics(i, "AMD")

		// Create AMD-SMI-like JSON structure
		gpu := map[string]interface{}{
			"device_id":            metrics.DeviceID,
			"name":                 metrics.Name,
			"gpu_busy_percent":     fmt.Sprintf("%.1f", metrics.ComputeUtilization),
			"memory_busy_percent":  fmt.Sprintf("%.1f", metrics.MemoryUtilization),
			"temperature":          fmt.Sprintf("%.1f", metrics.Temperature),
			"average_socket_power": fmt.Sprintf("%.1f", metrics.PowerUsage),
			"memory": map[string]interface{}{
				"used":  metrics.MemoryUsed,
				"total": metrics.MemoryTotal,
			},
		}
		gpus[i] = gpu
	}

	// Wrap in typical AMD-SMI JSON format
	response := map[string]interface{}{
		"devices": gpus,
	}

	jsonBytes, err := json.Marshal(response)
	if err != nil {
		return "", fmt.Errorf("failed to marshal mock AMD-SMI response: %w", err)
	}

	return string(jsonBytes), nil
}

// handleNVIDIASMICommand simulates nvidia-smi command output
func (m *SSHClient) handleNVIDIASMICommand(node, command string) (string, error) {
	// Generate mock GPU data
	gpusPerNode := 4 // Typical for many NVIDIA setups

	if strings.Contains(command, "--format=csv") {
		// CSV format response
		var lines []string
		for i := 0; i < gpusPerNode; i++ {
			metrics := m.dataGen.GenerateGPUMetrics(i, "NVIDIA")
			line := fmt.Sprintf("%d, %s, %.1f, %.1f, %d, %d, %.1f, %.1f",
				metrics.DeviceID,
				metrics.Name,
				metrics.ComputeUtilization,
				metrics.MemoryUtilization,
				metrics.MemoryUsed/(1024*1024),  // Convert to MB
				metrics.MemoryTotal/(1024*1024), // Convert to MB
				metrics.Temperature,
				metrics.PowerUsage,
			)
			lines = append(lines, line)
		}
		return strings.Join(lines, "\n"), nil
	}

	// JSON format response (if implemented)
	gpus := make([]map[string]interface{}, gpusPerNode)
	for i := 0; i < gpusPerNode; i++ {
		metrics := m.dataGen.GenerateGPUMetrics(i, "NVIDIA")
		gpu := map[string]interface{}{
			"index":              metrics.DeviceID,
			"name":               metrics.Name,
			"utilization.gpu":    fmt.Sprintf("%.1f %%", metrics.ComputeUtilization),
			"utilization.memory": fmt.Sprintf("%.1f %%", metrics.MemoryUtilization),
			"memory.used":        fmt.Sprintf("%d MiB", metrics.MemoryUsed/(1024*1024)),
			"memory.total":       fmt.Sprintf("%d MiB", metrics.MemoryTotal/(1024*1024)),
			"temperature.gpu":    fmt.Sprintf("%.1f C", metrics.Temperature),
			"power.draw":         fmt.Sprintf("%.1f W", metrics.PowerUsage),
		}
		gpus[i] = gpu
	}

	response := map[string]interface{}{
		"gpus": gpus,
	}

	jsonBytes, err := json.Marshal(response)
	if err != nil {
		return "", fmt.Errorf("failed to marshal mock NVIDIA-SMI response: %w", err)
	}

	return string(jsonBytes), nil
}

// handleCommandCheck simulates command availability checking
func (m *SSHClient) handleCommandCheck(command, node string) (string, error) {
	// Simulate different nodes having different GPU types
	switch command {
	case "amd-smi":
		if strings.Contains(node, "frontier") {
			return "available", nil
		}
		return "not available", nil
	case "nvidia-smi":
		if strings.Contains(node, "nvidia") || strings.Contains(node, "gpu") {
			return "available", nil
		}
		return "not available", nil
	default:
		return "not available", nil
	}
}

// SetFailureRate sets the probability of simulated SSH failures
func (m *SSHClient) SetFailureRate(rate float64) {
	m.failureRate = rate
}

// SetCustomResponse sets a custom response for a specific command
func (m *SSHClient) SetCustomResponse(command, response string) {
	m.responses[command] = response
}

// ClearCustomResponses removes all custom responses
func (m *SSHClient) ClearCustomResponses() {
	m.responses = make(map[string]string)
}
