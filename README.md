# Cluster Monitor

A modern TUI (Terminal User Interface) GPU monitoring tool for Slurm clusters, specifically designed for the Frontier supercomputer. This tool provides an intuitive visual interface to monitor GPU statistics across all nodes allocated to your jobs in real-time.

### 🎨 New Enhanced UI

The redesigned interface features:
- **Main Menu**: Overview of all your jobs with status indicators
- **Visual Metrics**: Grid-based heatmap showing GPU utilization across nodes  
- **Interactive Navigation**: Seamless switching between different metrics
- **Detailed Views**: Deep-dive into individual GPU performance
- **Smart Alerts**: Color-coded warnings for problematic GPUs

## Features

- **Real-time GPU monitoring**: Monitor compute utilization, memory usage, temperature, and power consumption
- **Multi-node support**: Automatically discovers and monitors all nodes allocated to your job
- **Interactive TUI**: Navigate between nodes and GPUs with keyboard controls
- **SSH-based monitoring**: Connects to compute nodes via SSH to execute AMD-SMI commands
- **Robust error handling**: Retry logic for SSH connections and graceful error reporting
- **Configurable refresh intervals**: Customize update frequency and SSH timeouts

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea): TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss): Terminal styling
- AMD-SMI tools (must be available on compute nodes)
- SSH access to compute nodes

## Usage

### Basic Usage

```bash
# New enhanced UI (recommended) 
./cluster-monitor-new --dev

# Original single-job monitor
./cluster-monitor 12345

# Use SLURM_JOB_ID environment variable (automatically set in Slurm jobs)
./cluster-monitor
```

### New UI Navigation

**Main Menu:**
- Navigate jobs with ↑/↓ or j/k
- Press Enter on running jobs to view metrics
- See job status, runtime, and health at a glance

**Metrics View:**  
- Switch metrics with ←/→ or h/l (GPU util, memory, temp, power)
- Visual grid shows each node as a cell, each GPU as colored squares
- Colors indicate utilization levels (blue=idle, green=normal, yellow=active, red=critical)
- Press Enter on GPUs for detailed information

### Configuration via Environment Variables

```bash
# Set refresh interval (default: 5s)
export CLUSTER_MONITOR_REFRESH=10s

# Set SSH timeout (default: 10s)
export CLUSTER_MONITOR_SSH_TIMEOUT=15s

# Set custom SSH key path (default: ~/.ssh/id_rsa)
export CLUSTER_MONITOR_SSH_KEY=/path/to/your/key

./cluster-monitor 12345
```

### Controls

- **↑/↓** or **j/k**: Navigate between nodes
- **←/→** or **h/l**: Navigate between GPUs on the current node
- **r**: Manually refresh data
- **q** or **Ctrl+C**: Quit

## Building

```bash
go build -o cluster-monitor main.go
```

## Project Structure

The project is organized into modular packages for maintainability and extensibility:

```
pkg/
├── types/          # Core data types and configuration
├── gpu/            # Abstract GPU provider interface
├── amd/            # AMD GPU provider implementation
├── nvidia/         # NVIDIA GPU provider (stub for future implementation)
├── ssh/            # SSH connection management
├── slurm/          # Slurm integration
├── tui/            # Terminal UI components
└── monitor/        # Main monitoring orchestration
```

This modular design makes it easy to:
- Add support for new GPU vendors (NVIDIA, Intel, etc.)
- Swap out different cluster management systems
- Customize the UI or add new display modes
- Test individual components in isolation

## Testing & Development

The project includes comprehensive testing capabilities and a development mode for local development without requiring Slurm or actual GPUs.

### Development Mode

Run the application with mock data for local development:

```bash
# Basic development mode with default scenario
./cluster-monitor --dev

# Specific scenarios for different testing needs
./cluster-monitor --dev --scenario=frontier        # Simulates Frontier supercomputer
./cluster-monitor --dev --scenario=mixed_cluster   # AMD + NVIDIA mixed environment  
./cluster-monitor --dev --scenario=large_job       # 16-node allocation
./cluster-monitor --dev --scenario=large32         # 32-node allocation for scale testing
./cluster-monitor --dev --scenario=unstable        # Simulates network failures

# Custom job ID
./cluster-monitor --dev --job=67890
```

Available scenarios:
- **`frontier`**: 4-node Frontier-like setup with AMD GPUs
- **`mixed_cluster`**: Mixed AMD/NVIDIA environment
- **`large_job`**: Large 16-node allocation for scale testing
- **`large32`**: Very large 32-node allocation for stress testing
- **`unstable`**: Simulates network failures and SSH timeouts

### Mock Data Generation

The testing framework generates realistic GPU metrics including:

- **Realistic GPU models**: AMD Instinct MI250X, NVIDIA A100, etc.
- **Dynamic utilization patterns**: Training, inference, idle, memory-bound, compute-bound
- **Realistic value ranges**: Temperature (30-90°C), Power (50-700W), Memory usage
- **Time-varying data**: Metrics change over time to simulate real workloads
- **Network simulation**: SSH failures, timeouts, and connection issues

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific test suites
go test ./test/unit/...        # Unit tests
go test ./test/integration/... # Integration tests

# Run benchmarks
go test ./test/integration/... -bench=.
```

### Test Coverage

The test suite covers:

- **Unit Tests**:
  - Data generation utilities
  - Mock provider functionality
  - SSH/Slurm client mocking
  - Configuration handling

- **Integration Tests**:
  - Full TUI functionality with mock data
  - Different scenario testing
  - Error handling and edge cases
  - Performance benchmarks

### Local Development Workflow

1. **UI Development**: Use `--dev` mode to iterate on TUI design
   ```bash
   ./cluster-monitor --dev --scenario=large_job
   ```

2. **Error Handling**: Test with unstable connections
   ```bash
   ./cluster-monitor --dev --scenario=unstable
   ```

3. **Performance Testing**: Use large datasets
   ```bash
   ./cluster-monitor --dev --scenario=large_job
   ```

4. **Cross-Platform Testing**: Mock different GPU vendors
   ```bash
   ./cluster-monitor --dev --scenario=mixed_cluster
   ```

## How It Works

1. **Job Discovery**: Uses `squeue` command to get the list of nodes allocated to your job
2. **Node Parsing**: Parses Slurm node list format (e.g., "node[001-003,005]")
3. **SSH Connections**: Establishes SSH connections to each compute node
4. **GPU Metrics Collection**: Executes `amd-smi metric --json` on each node
5. **Data Aggregation**: Collects and parses GPU metrics from all nodes
6. **TUI Display**: Presents data in an interactive terminal interface

## Prerequisites

- SSH access to compute nodes (password-less recommended)
- AMD-SMI tools installed on compute nodes
- Valid Slurm job allocation

## Troubleshooting

- **SSH connection failures**: Ensure SSH keys are properly configured and you have access to the compute nodes
- **AMD-SMI not found**: Verify AMD-SMI tools are installed and in PATH on compute nodes
- **Permission denied**: Make sure you have appropriate permissions to access GPU metrics
- **No nodes found**: Verify the job ID is correct and the job is currently running
