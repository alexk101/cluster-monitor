package amd

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/gpu"
	"github.com/alexk101/cluster-monitor/pkg/types"
)

// Provider implements the GPU provider interface for AMD GPUs
type Provider struct{}

// NewProvider creates a new AMD GPU provider
func NewProvider() gpu.Provider {
	return &Provider{}
}

// GetName returns the name of this provider
func (p *Provider) GetName() string {
	return "AMD"
}

// IsAvailable checks if AMD-SMI is available on the given node
func (p *Provider) IsAvailable(ctx context.Context, nodeName string, sshExecutor gpu.SSHExecutor) bool {
	// Try to execute amd-smi --version to check availability
	output, err := sshExecutor(nodeName, "command -v amd-smi > /dev/null 2>&1 && echo 'available' || echo 'not available'")
	if err != nil {
		return false
	}

	return strings.Contains(strings.TrimSpace(output), "available")
}

// CollectMetrics collects GPU metrics from an AMD GPU node
func (p *Provider) CollectMetrics(ctx context.Context, nodeName string, sshExecutor gpu.SSHExecutor) (types.NodeMetrics, error) {
	nodeMetrics := types.NodeMetrics{
		NodeName:    nodeName,
		GPUs:        make([]types.GPUMetrics, 0),
		LastUpdated: time.Now(),
	}

	// AMD-SMI command to get GPU information in JSON format
	command := "amd-smi metric --json 2>/dev/null || amd-smi list --json"

	output, err := sshExecutor(nodeName, command)
	if err != nil {
		nodeMetrics.Error = fmt.Sprintf("Failed to execute amd-smi: %v", err)
		return nodeMetrics, nil
	}

	// Parse the AMD-SMI JSON output
	err = p.parseAMDSMIOutput(output, &nodeMetrics)
	if err != nil {
		nodeMetrics.Error = fmt.Sprintf("Failed to parse amd-smi output: %v", err)
		return nodeMetrics, nil
	}

	return nodeMetrics, nil
}

// parseAMDSMIOutput parses the JSON output from amd-smi
func (p *Provider) parseAMDSMIOutput(output string, nodeMetrics *types.NodeMetrics) error {
	// Handle potential non-JSON output gracefully
	output = strings.TrimSpace(output)
	if output == "" {
		return fmt.Errorf("empty amd-smi output")
	}

	// If the output doesn't start with '{' or '[', it's probably not JSON
	if !strings.HasPrefix(output, "{") && !strings.HasPrefix(output, "[") {
		// Try to parse as simple text output and create basic GPU entries
		lines := strings.Split(output, "\n")
		for i, line := range lines {
			if strings.Contains(line, "GPU") || strings.Contains(line, "gfx") {
				gpu := types.GPUMetrics{
					DeviceID: i,
					Name:     strings.TrimSpace(line),
				}
				nodeMetrics.GPUs = append(nodeMetrics.GPUs, gpu)
			}
		}
		return nil
	}

	var amdSMIData interface{}
	err := json.Unmarshal([]byte(output), &amdSMIData)
	if err != nil {
		return fmt.Errorf("failed to unmarshal AMD-SMI JSON: %w", err)
	}

	// Handle both array and object formats
	switch data := amdSMIData.(type) {
	case []interface{}:
		// Array format
		for i, device := range data {
			if deviceMap, ok := device.(map[string]interface{}); ok {
				gpu := p.extractGPUMetrics(deviceMap, i)
				nodeMetrics.GPUs = append(nodeMetrics.GPUs, gpu)
			}
		}
	case map[string]interface{}:
		// Object format - check for devices array
		if devices, ok := data["devices"].([]interface{}); ok {
			for i, device := range devices {
				if deviceMap, ok := device.(map[string]interface{}); ok {
					gpu := p.extractGPUMetrics(deviceMap, i)
					nodeMetrics.GPUs = append(nodeMetrics.GPUs, gpu)
				}
			}
		} else {
			// Single device format
			gpu := p.extractGPUMetrics(data, 0)
			nodeMetrics.GPUs = append(nodeMetrics.GPUs, gpu)
		}
	}

	return nil
}

// extractGPUMetrics extracts GPU metrics from a device map
func (p *Provider) extractGPUMetrics(deviceMap map[string]interface{}, deviceID int) types.GPUMetrics {
	gpu := types.GPUMetrics{
		DeviceID: deviceID,
	}

	// Try different possible field names for GPU name
	for _, nameField := range []string{"name", "product_name", "device_name", "gpu_name"} {
		if name, ok := deviceMap[nameField].(string); ok {
			gpu.Name = name
			break
		}
	}

	// Try different possible field names for utilization
	for _, utilField := range []string{"gpu_busy_percent", "utilization", "gpu_util", "busy_percent"} {
		if util, ok := deviceMap[utilField].(float64); ok {
			gpu.ComputeUtilization = util
			break
		}
		// Handle string numbers
		if utilStr, ok := deviceMap[utilField].(string); ok {
			if util, err := strconv.ParseFloat(strings.TrimSuffix(utilStr, "%"), 64); err == nil {
				gpu.ComputeUtilization = util
				break
			}
		}
	}

	// Try different possible field names for memory utilization
	for _, memUtilField := range []string{"memory_busy_percent", "memory_util", "mem_util", "vram_util"} {
		if memUtil, ok := deviceMap[memUtilField].(float64); ok {
			gpu.MemoryUtilization = memUtil
			break
		}
		// Handle string numbers
		if memUtilStr, ok := deviceMap[memUtilField].(string); ok {
			if memUtil, err := strconv.ParseFloat(strings.TrimSuffix(memUtilStr, "%"), 64); err == nil {
				gpu.MemoryUtilization = memUtil
				break
			}
		}
	}

	// Try different possible field names for temperature
	for _, tempField := range []string{"temperature", "temp", "gpu_temp", "junction_temp"} {
		if temp, ok := deviceMap[tempField].(float64); ok {
			gpu.Temperature = temp
			break
		}
		// Handle string numbers
		if tempStr, ok := deviceMap[tempField].(string); ok {
			if temp, err := strconv.ParseFloat(strings.TrimSuffix(tempStr, "°C"), 64); err == nil {
				gpu.Temperature = temp
				break
			}
		}
	}

	// Try different possible field names for power
	for _, powerField := range []string{"power", "power_usage", "average_socket_power", "gpu_power"} {
		if power, ok := deviceMap[powerField].(float64); ok {
			gpu.PowerUsage = power
			break
		}
		// Handle string numbers
		if powerStr, ok := deviceMap[powerField].(string); ok {
			if power, err := strconv.ParseFloat(strings.TrimSuffix(powerStr, "W"), 64); err == nil {
				gpu.PowerUsage = power
				break
			}
		}
	}

	// Try to extract memory information
	if memInfo, ok := deviceMap["memory"].(map[string]interface{}); ok {
		if used, ok := memInfo["used"].(float64); ok {
			gpu.MemoryUsed = uint64(used)
		}
		if total, ok := memInfo["total"].(float64); ok {
			gpu.MemoryTotal = uint64(total)
		}
	}

	return gpu
}
