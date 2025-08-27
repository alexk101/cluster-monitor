graph TD
    A["main.go<br/>Entry Point"] --> B["monitor/Monitor<br/>Orchestrates Everything"]
    
    B --> C["slurm/Client<br/>Job Discovery"]
    B --> D["ssh/Client<br/>Remote Execution"]
    B --> E["gpu/Manager<br/>Provider Management"]
    B --> F["tui/Model<br/>User Interface"]
    
    C --> C1["squeue commands<br/>Node parsing"]
    D --> D1["SSH with retries<br/>Command execution"]
    
    E --> G["amd/Provider<br/>AMD-SMI Integration"]
    E --> H["nvidia/Provider<br/>Future NVIDIA Support"]
    
    G --> G1["amd-smi commands<br/>JSON parsing"]
    H --> H1["nvidia-smi commands<br/>CSV parsing"]
    
    F --> F1["Bubble Tea TUI<br/>Real-time display"]
    
    B --> I["types/Config<br/>Configuration"]
    B --> J["types/GPUMetrics<br/>Data Models"]
    
    style A fill:#e1f5fe
    style B fill:#f3e5f5
    style C fill:#e8f5e8
    style D fill:#e8f5e8
    style E fill:#fff3e0
    style F fill:#fce4ec
    style G fill:#fff8e1
    style H fill:#fff8e1,stroke-dasharray: 5 5
    style I fill:#f1f8e9
    style J fill:#f1f8e9