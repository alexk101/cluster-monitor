package gpu

import (
	"context"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// Provider defines the interface for GPU monitoring providers
type Provider interface {
	// GetName returns the name of the GPU provider (e.g., "AMD", "NVIDIA")
	GetName() string

	// CollectMetrics collects GPU metrics from a single node
	// It takes the node name and an SSH executor function
	CollectMetrics(ctx context.Context, nodeName string, sshExecutor SSHExecutor) (types.NodeMetrics, error)

	// IsAvailable checks if this provider can be used on the given node
	IsAvailable(ctx context.Context, nodeName string, sshExecutor SSHExecutor) bool
}

// SSHExecutor is a function type for executing commands on remote nodes
type SSHExecutor func(node, command string) (string, error)

// Manager manages multiple GPU providers and selects the appropriate one
type Manager struct {
	providers []Provider
}

// NewManager creates a new GPU provider manager
func NewManager() *Manager {
	return &Manager{
		providers: make([]Provider, 0),
	}
}

// RegisterProvider registers a new GPU provider
func (m *Manager) RegisterProvider(provider Provider) {
	m.providers = append(m.providers, provider)
}

// GetProvider returns the appropriate provider for the given node
func (m *Manager) GetProvider(ctx context.Context, nodeName string, sshExecutor SSHExecutor) Provider {
	for _, provider := range m.providers {
		if provider.IsAvailable(ctx, nodeName, sshExecutor) {
			return provider
		}
	}
	return nil
}

// CollectMetrics collects metrics using the appropriate provider for the node
func (m *Manager) CollectMetrics(ctx context.Context, nodeName string, sshExecutor SSHExecutor) (types.NodeMetrics, error) {
	provider := m.GetProvider(ctx, nodeName, sshExecutor)
	if provider == nil {
		return types.NodeMetrics{
			NodeName:    nodeName,
			GPUs:        make([]types.GPUMetrics, 0),
			LastUpdated: time.Now(),
			Error:       "No suitable GPU provider found",
		}, nil
	}

	return provider.CollectMetrics(ctx, nodeName, sshExecutor)
}
