graph TD
    A["main.go<br/>--dev flag"] --> B{"Development Mode?"}
    
    B -->|Yes| C["mock/Monitor<br/>Mock Data"]
    B -->|No| D["monitor/Monitor<br/>Real Data"]
    
    C --> E["Mock Components"]
    D --> F["Real Components"]
    
    E --> G["mock/SlurmClient<br/>Simulated Jobs"]
    E --> H["mock/SSHClient<br/>Simulated Commands"]
    E --> I["mock/GPUProvider<br/>Generated Metrics"]
    
    F --> J["slurm/Client<br/>Real squeue"]
    F --> K["ssh/Client<br/>Real SSH"]
    F --> L["amd/Provider<br/>Real AMD-SMI"]
    
    G --> M["testutil/DataGenerator<br/>Realistic GPU Data"]
    H --> M
    I --> M
    
    M --> N["Types:<br/>- AMD Instinct MI250X<br/>- NVIDIA A100<br/>- Various Workloads"]
    
    C --> O["tui/Model<br/>Same UI"]
    D --> O
    
    P["Tests"] --> Q["Unit Tests<br/>test/unit/"]
    P --> R["Integration Tests<br/>test/integration/"]
    
    Q --> S["Mock Components<br/>Data Generation<br/>SSH Simulation"]
    R --> T["Full TUI Flow<br/>Scenarios<br/>Error Handling"]
    
    style A fill:#e1f5fe
    style C fill:#fff3e0
    style D fill:#e8f5e8
    style M fill:#fce4ec
    style O fill:#f3e5f5
    style P fill:#e0f2f1
    
    style B fill:#fff9c4
    style N fill:#fff8e1