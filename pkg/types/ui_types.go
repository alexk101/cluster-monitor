package types

import "time"

// JobInfo represents a Slurm job for the main menu
type JobInfo struct {
	JobID      uint32        `json:"job_id"`
	Name       string        `json:"name"`
	Command    string        `json:"command"`
	State      JobState      `json:"state"`
	NodeCount  int           `json:"node_count"`
	Runtime    time.Duration `json:"runtime"`
	QueueTime  time.Duration `json:"queue_time"`
	StartTime  time.Time     `json:"start_time"`
	SubmitTime time.Time     `json:"submit_time"`
	Nodes      []string      `json:"nodes"`
	Status     JobStatus     `json:"status"`
}

// JobState represents the state of a Slurm job
type JobState string

const (
	JobStatePending   JobState = "PENDING"
	JobStateRunning   JobState = "RUNNING"
	JobStateCompleted JobState = "COMPLETED"
	JobStateFailed    JobState = "FAILED"
	JobStateCancelled JobState = "CANCELLED"
	JobStateTimeout   JobState = "TIMEOUT"
)

// JobStatus represents the health status of a running job
type JobStatus string

const (
	JobStatusHealthy  JobStatus = "healthy"  // ✓ All GPUs working normally
	JobStatusWarning  JobStatus = "warning"  // ⚠ Some issues detected
	JobStatusCritical JobStatus = "critical" // ✗ Serious problems
	JobStatusUnknown  JobStatus = "unknown"  // ? Cannot determine status
)

// MetricType represents different GPU metrics we can visualize
type MetricType string

const (
	MetricGPUUtilization    MetricType = "gpu_utilization"
	MetricMemoryUtilization MetricType = "memory_utilization"
	MetricMemoryUsage       MetricType = "memory_usage"
	MetricTemperature       MetricType = "temperature"
	MetricPowerUsage        MetricType = "power_usage"
)

// MetricInfo contains metadata about a metric
type MetricInfo struct {
	Type        MetricType `json:"type"`
	Name        string     `json:"name"`
	Unit        string     `json:"unit"`
	MinValue    float64    `json:"min_value"`
	MaxValue    float64    `json:"max_value"`
	CriticalMax float64    `json:"critical_max"`
	WarningMax  float64    `json:"warning_max"`
}

// ViewMode represents different viewing modes for the metrics window
type ViewMode string

const (
	ViewModeAll         ViewMode = "all"
	ViewModeProblematic ViewMode = "problematic"
	ViewModeIdle        ViewMode = "idle"
)

// TimeRange represents different time ranges for historical data
type TimeRange string

const (
	TimeRangeRealTime TimeRange = "realtime"
	TimeRange1Hour    TimeRange = "1h"
	TimeRange4Hours   TimeRange = "4h"
	TimeRange24Hours  TimeRange = "24h"
)

// ColorScheme represents different color schemes for visualization
type ColorScheme string

const (
	ColorSchemeDefault    ColorScheme = "default"
	ColorSchemeColorblind ColorScheme = "colorblind"
	ColorSchemeMonochrome ColorScheme = "monochrome"
)

// GridLayout contains information about how to layout the grid
type GridLayout struct {
	Columns    int `json:"columns"`
	Rows       int `json:"rows"`
	NodeWidth  int `json:"node_width"`
	NodeHeight int `json:"node_height"`
	GPUsPerRow int `json:"gpus_per_row"`
	GPUSize    int `json:"gpu_size"`
	Spacing    int `json:"spacing"`
}

// AlertLevel represents different alert severity levels
type AlertLevel int

const (
	AlertLevelNone AlertLevel = iota
	AlertLevelInfo
	AlertLevelWarning
	AlertLevelCritical
)

// Alert represents a system alert
type Alert struct {
	Level   AlertLevel `json:"level"`
	Message string     `json:"message"`
	NodeID  string     `json:"node_id"`
	GPUID   int        `json:"gpu_id"`
	Metric  MetricType `json:"metric"`
	Value   float64    `json:"value"`
	Time    time.Time  `json:"time"`
}

// GetAllMetrics returns information about all available metrics
func GetAllMetrics() []MetricInfo {
	return []MetricInfo{
		{
			Type:        MetricGPUUtilization,
			Name:        "GPU Utilization",
			Unit:        "%",
			MinValue:    0,
			MaxValue:    100,
			WarningMax:  90,
			CriticalMax: 95,
		},
		{
			Type:        MetricMemoryUtilization,
			Name:        "Memory Utilization",
			Unit:        "%",
			MinValue:    0,
			MaxValue:    100,
			WarningMax:  85,
			CriticalMax: 95,
		},
		{
			Type:        MetricMemoryUsage,
			Name:        "Memory Usage",
			Unit:        "GB",
			MinValue:    0,
			MaxValue:    80, // Typical for high-end GPUs
			WarningMax:  68,
			CriticalMax: 76,
		},
		{
			Type:        MetricTemperature,
			Name:        "Temperature",
			Unit:        "°C",
			MinValue:    20,
			MaxValue:    100,
			WarningMax:  85,
			CriticalMax: 95,
		},
		{
			Type:        MetricPowerUsage,
			Name:        "Power Usage",
			Unit:        "W",
			MinValue:    0,
			MaxValue:    700, // High-end GPU max
			WarningMax:  600,
			CriticalMax: 650,
		},
	}
}

// GetMetricInfo returns information for a specific metric type
func GetMetricInfo(metricType MetricType) MetricInfo {
	for _, info := range GetAllMetrics() {
		if info.Type == metricType {
			return info
		}
	}
	// Default fallback
	return MetricInfo{
		Type:     metricType,
		Name:     string(metricType),
		Unit:     "",
		MinValue: 0,
		MaxValue: 100,
	}
}
