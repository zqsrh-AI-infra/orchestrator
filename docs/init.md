# Role: Senior Go Backend Engineer

# Task: Implement a High-Performance Model Orchestration Service

# Context:
This service acts as an orchestration layer between an API Gateway and multiple Rust-based inference engines. It manages model instance registration, health monitoring, load balancing, and request dispatching.

# Tech Stack:
- Framework: Gin (Web), Zap (Logging), Viper (Config)
- Metrics: Prometheus
- Communication: HTTP/JSON (to Rust engines)
- Concurrency: Goroutines & Channels

# Project Structure:
.
├── cmd/orchestrator/main.go         # Entry point
├── internal/
│   ├── api/                         # Handlers & Routing
│   ├── config/                      # Configuration mapping
│   ├── core/                        # Core Logic
│   │   ├── registry.go              # Model instance management
│   │   ├── scheduler.go             # Load balancing & Dispatching
│   │   └── health.go                # Background health checker
│   ├── inference/                   # HTTP client for Rust engines
│   └── metrics/                     # Prometheus instrumentation
└── pkg/                             # Shared utilities

# Functional Requirements:
1. **Model Registry**:
   - Thread-safe storage for model instances (URL, ModelID, Status, Weight).
   - Support dynamic registration via POST /internal/register.
2. **Health Check**:
   - Implement a background cron-job (ticker) that pings Rust instances every 5s.
   - Mark instances as 'unhealthy' after 2 failed attempts; remove from active pool.
3. **Load Balancer**:
   - Implement "Least-Request" or "Weighted Round Robin" strategy.
   - Ensure the scheduler skips unhealthy instances.
4. **Inference Client**:
   - Use a pre-configured `http.Client` with `MaxIdleConnsPerHost=100`.
   - Implement request timeout (context-based) and simple retry logic (max 3 times).
5. **Observability**:
   - Expose `/metrics` endpoint for Prometheus.
   - Track: request_latency_seconds, active_inference_tasks, instance_error_rate.

# Code Specification:
- Use `RWMutex` for high-read/low-write registry operations.
- All service methods must accept `context.Context`.
- Use structured logging (Zap) for all errors.
- Define clear Interfaces for Registry and Scheduler to allow mocking.

# Output:
Please generate the core implementation files in `internal/core/` and `internal/inference/` first, focusing on the thread-safe registry and the background health check logic.
