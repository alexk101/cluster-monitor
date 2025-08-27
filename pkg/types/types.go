package types

import "time"

// GPUMetrics represents the metrics we want to collect for each GPU
type GPUMetrics struct {
	DeviceID           int     `json:"device_id"`
	Name               string  `json:"name"`
	ComputeUtilization float64 `json:"compute_utilization"`
	MemoryUtilization  float64 `json:"memory_utilization"`
	MemoryUsed         uint64  `json:"memory_used"`
	MemoryTotal        uint64  `json:"memory_total"`
	Temperature        float64 `json:"temperature"`
	PowerUsage         float64 `json:"power_usage"`
}

// NodeMetrics represents all GPU metrics for a single node
type NodeMetrics struct {
	NodeName    string       `json:"node_name"`
	GPUs        []GPUMetrics `json:"gpus"`
	LastUpdated time.Time    `json:"last_updated"`
	Error       string       `json:"error,omitempty"`
}

// ClusterMetrics represents metrics for the entire job allocation
type ClusterMetrics struct {
	JobID     uint32        `json:"job_id"`
	Nodes     []NodeMetrics `json:"nodes"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// Config represents the application configuration
type Config struct {
	RefreshInterval time.Duration `json:"refresh_interval"`
	SSHTimeout      time.Duration `json:"ssh_timeout"`
	SSHKeyPath      string        `json:"ssh_key_path"`
	UseSSHKey       bool          `json:"use_ssh_key"`
	MaxRetries      int           `json:"max_retries"`
	RetryDelay      time.Duration `json:"retry_delay"`
}
