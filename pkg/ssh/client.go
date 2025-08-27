package ssh

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/alexk101/cluster-monitor/pkg/types"
)

// Client manages SSH connections and command execution
type Client struct {
	config types.Config
}

// NewClient creates a new SSH client
func NewClient(config types.Config) *Client {
	return &Client{
		config: config,
	}
}

// ExecuteCommand runs a command on a remote node via SSH with retries
func (c *Client) ExecuteCommand(node, command string) (string, error) {
	var lastErr error

	for attempt := 0; attempt < c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(c.config.RetryDelay)
		}

		args := []string{
			"-o", fmt.Sprintf("ConnectTimeout=%d", int(c.config.SSHTimeout.Seconds())),
			"-o", "StrictHostKeyChecking=no",
			"-o", "UserKnownHostsFile=/dev/null",
			"-o", "LogLevel=ERROR",
		}

		// Add SSH key if configured
		if c.config.UseSSHKey && c.config.SSHKeyPath != "" {
			if _, err := os.Stat(c.config.SSHKeyPath); err == nil {
				args = append(args, "-i", c.config.SSHKeyPath)
			}
		}

		args = append(args, node, command)

		cmd := exec.Command("ssh", args...)
		var out bytes.Buffer
		var stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr

		err := cmd.Run()
		if err == nil {
			return out.String(), nil
		}

		lastErr = fmt.Errorf("ssh command failed on %s (attempt %d/%d): %w, stderr: %s",
			node, attempt+1, c.config.MaxRetries, err, stderr.String())

		// Log the attempt if it's not the last one
		if attempt < c.config.MaxRetries-1 {
			log.Printf("SSH attempt %d failed for node %s, retrying...", attempt+1, node)
		}
	}

	return "", lastErr
}
