package types

import (
	"os"
	"path/filepath"
	"time"
)

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		RefreshInterval: 5 * time.Second,
		SSHTimeout:      10 * time.Second,
		SSHKeyPath:      filepath.Join(os.Getenv("HOME"), ".ssh", "id_rsa"),
		UseSSHKey:       true,
		MaxRetries:      3,
		RetryDelay:      2 * time.Second,
	}
}

// LoadConfigFromEnv loads configuration from environment variables
func LoadConfigFromEnv() Config {
	config := DefaultConfig()

	// Override config from environment variables if present
	if refreshStr := os.Getenv("CLUSTER_MONITOR_REFRESH"); refreshStr != "" {
		if duration, err := time.ParseDuration(refreshStr); err == nil {
			config.RefreshInterval = duration
		}
	}

	if sshTimeoutStr := os.Getenv("CLUSTER_MONITOR_SSH_TIMEOUT"); sshTimeoutStr != "" {
		if duration, err := time.ParseDuration(sshTimeoutStr); err == nil {
			config.SSHTimeout = duration
		}
	}

	if sshKeyPath := os.Getenv("CLUSTER_MONITOR_SSH_KEY"); sshKeyPath != "" {
		config.SSHKeyPath = sshKeyPath
	}

	return config
}
