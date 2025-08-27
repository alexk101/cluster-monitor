# Overview of TUI

## Main Menu

The main menu shows a row by row representation of all jobs for the current user. Each row displays:
- Job ID
- Job name/command
- Job state (RUNNING, PENDING, COMPLETED, etc.)
- Node count 
- Runtime/Queue time
- Quick status indicator (✓ for healthy, ⚠ for issues, ✗ for problems)

The user can navigate jobs with up/down arrow keys. If the selected job is RUNNING and the user presses Enter, we enter the metrics window for that job.

**Controls:**
- `↑/↓` or `j/k`: Navigate jobs
- `Enter`: Enter metrics view (for running jobs only)
- `r`: Refresh job list
- `q`: Quit application

## Metrics Window

The metrics window provides a visual heatmap representation where:
- **Grid Layout**: Each cell represents a compute node
- **GPU Representation**: Within each cell, `N` colored squares represent GPUs
- **Color Coding**: Each square's color indicates the metric value (e.g., utilization %)
- **Real-time Updates**: Display refreshes automatically every few seconds

### Layout Details

```
┌─ Job 12345: ML Training (frontier001-004) ──────────────────┐
│                                                             │
│  Node: frontier001    Node: frontier002    Node: frontier003│
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│  │ ████ ████ ████ │  │ ████ ████ ████ │  │ ████ ████ ████ │
│  │ ████ ████ ████ │  │ ████ ████ ████ │  │ ████ ████ ████ │
│  │ ████ ████      │  │ ████ ████      │  │ ████ ████      │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘
│                                                             │
│  Metric: GPU Utilization                    Updated: 14:23  │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ 0%    25%    50%    75%    100% │ ▲ 89.2% │ ⚠ 2 alerts ││
│  │ ████████████████████████████████ │        │             ││
│  └─────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────┘
```

### Enhanced Features

**Multiple Metrics Support:**
- GPU Utilization (%)
- Memory Utilization (%)
- Temperature (°C)  
- Power Usage (W)
- Memory Usage (GB)

**Visual Enhancements:**
- Color gradients: Cool (blue/green) → Warm (yellow/orange/red)
- Smooth transitions between metric switches
- Blinking/pulsing for critical alerts
- Node labels with optional details

**Interactive Features:**
- Hover/select individual GPUs for detailed info
- Zoom in/out for large allocations
- Filter nodes (show only problematic ones)
- Historical view (last 1h, 4h, 24h)

**Controls:**
- `←/→` or `h/l`: Switch between metrics
- `↑/↓` or `j/k`: Navigate nodes (when many nodes)
- `Enter`: Show detailed view of selected GPU
- `f`: Filter view (all/problematic/idle)
- `z`: Toggle zoom levels
- `t`: Toggle time range (real-time/1h/4h/24h)
- `Esc`: Return to main menu
- `r`: Force refresh
- `?`: Show help overlay

## Detailed GPU View (Bonus)

When pressing Enter on a specific GPU, show detailed information:

```
┌─ GPU Details: frontier001 GPU #3 ────────────────────────────┐
│                                                              │
│  Device: AMD Instinct MI250X                                │
│  UUID: GPU-a1b2c3d4-e5f6-7890-abcd-ef1234567890            │
│                                                              │
│  Current Metrics:           Trends (Last Hour):             │
│  ├─ Utilization: 87.3%     ┌─────────────────────────────┐  │
│  ├─ Memory: 23.1/64.0 GB   │    ▄▆█▇▆▅▄▃▂▁▂▃▄▅▆▇█       │  │
│  ├─ Temperature: 78.2°C    │                             │  │
│  └─ Power: 315.7W          └─────────────────────────────┘  │
│                                                              │
│  Running Processes:                                          │
│  ├─ python (PID 12345): 67.2% GPU, 18.3 GB                │
│  └─ pytorch_worker (PID 12346): 20.1% GPU, 4.8 GB         │
│                                                              │
│  Press Esc to return                                        │
└──────────────────────────────────────────────────────────────┘
```

## Smart Features

**Auto-scaling Layout:**
- Dynamically adjust grid size based on terminal dimensions
- Graceful degradation for small terminals
- Responsive node/GPU representation

**Alert System:**
- Color-coded severity levels
- Summary counter in status bar
- Automatic highlighting of problematic nodes/GPUs

**Performance Optimizations:**
- Efficient rendering (only update changed elements)
- Configurable refresh rates
- Smart data caching

**Accessibility:**
- Colorblind-friendly palettes
- ASCII-only mode for limited terminals
- Keyboard navigation for all features