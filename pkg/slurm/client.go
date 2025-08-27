package slurm

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Client handles Slurm operations
type Client struct{}

// NewClient creates a new Slurm client
func NewClient() *Client {
	return &Client{}
}

// GetJobNodes retrieves the list of nodes allocated to a job using squeue command
func (c *Client) GetJobNodes(jobID uint32) ([]string, error) {
	// Use squeue to get job information
	cmd := exec.Command("squeue", "-j", fmt.Sprintf("%d", jobID), "-h", "-o", "%N")
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to execute squeue: %w, stderr: %s", err, stderr.String())
	}

	nodeList := strings.TrimSpace(out.String())
	if nodeList == "" {
		return nil, fmt.Errorf("no nodes found for job %d", jobID)
	}

	// Parse Slurm node list format (e.g., "node[001-003,005]")
	nodes, err := c.parseNodeList(nodeList)
	if err != nil {
		return nil, fmt.Errorf("failed to parse node list: %w", err)
	}

	return nodes, nil
}

// parseNodeList parses Slurm node list format into individual node names
func (c *Client) parseNodeList(nodeList string) ([]string, error) {
	// This is a simplified parser - you may need to enhance it for complex node lists
	// For now, handle basic formats like "node001,node002" or "node[001-003]"

	var nodes []string

	// Handle comma-separated list first
	parts := strings.Split(nodeList, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)

		// Check if it's a range format like "node[001-003]"
		if strings.Contains(part, "[") && strings.Contains(part, "]") {
			// Extract prefix and range
			bracketStart := strings.Index(part, "[")
			bracketEnd := strings.Index(part, "]")

			prefix := part[:bracketStart]
			rangeStr := part[bracketStart+1 : bracketEnd]

			// Handle range like "001-003"
			if strings.Contains(rangeStr, "-") {
				rangeParts := strings.Split(rangeStr, "-")
				if len(rangeParts) == 2 {
					start, err1 := strconv.Atoi(rangeParts[0])
					end, err2 := strconv.Atoi(rangeParts[1])

					if err1 == nil && err2 == nil {
						for i := start; i <= end; i++ {
							nodes = append(nodes, fmt.Sprintf("%s%03d", prefix, i))
						}
						continue
					}
				}
			}
		}

		// If not a range, add as is
		nodes = append(nodes, part)
	}

	return nodes, nil
}
