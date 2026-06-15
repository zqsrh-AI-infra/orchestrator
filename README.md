# ModelFlow Orchestrator

High-performance model orchestration service that acts as a gateway between API Gateway and multiple Rust-based inference engines.

## Features

- **Model Registry**: Thread-safe storage for model instances with dynamic registration
- **Health Check**: Background health monitoring with automatic failover
- **Load Balancing**: Least-request scheduling algorithm for optimal instance selection
- **Inference Client**: HTTP client with retry logic and connection pooling
- **Observability**: Prometheus metrics endpoint for monitoring

## Architecture

```
┌─────────────┐     ┌──────────────────┐     ┌─────────────────┐
│   Client    │────▶│  Orchestrator    │────▶│  Rust Engine 1  │
└─────────────┘     │  (Go/Gin)        │     └─────────────────┘
                    │                  │     ┌─────────────────┐
                    │  - Registry      │────▶│  Rust Engine 2  │
                    │  - Health Check  │     └─────────────────┘
                    │  - Scheduler     │
                    │  - Metrics       │
                    └──────────────────┘
```

## Quick Start

### Prerequisites

- Go 1.25+
- Docker & Docker Compose

### Build

```bash
go mod download
go build -o orchestrator ./cmd/orchestrator
```

### Run

```bash
./orchestrator
```

### Docker Compose

```bash
docker-compose up -d
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus metrics |
| POST | `/infer` | Run inference |
| POST | `/internal/register` | Register model instance |
| DELETE | `/internal/register/:id` | Unregister instance |
| GET | `/internal/instances` | List all instances |

## Configuration

Configuration is managed via `config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

health:
  check_interval: "5s"
  max_failures: 2
  timeout: "5s"

inference:
  max_retries: 3
  max_concurrent: 1000
  timeout: "30s"
```

## Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `request_latency_seconds` | Histogram | Inference request latency |
| `active_inference_tasks` | Gauge | Current active tasks |
| `instance_error_total` | Counter | Instance error count |
| `instance_healthy` | Gauge | Instance health status |
| `registry_instances_total` | Gauge | Total registered instances |

## Register an Instance

```bash
curl -X POST http://localhost:8080/internal/register \
  -H "Content-Type: application/json" \
  -d '{
    "id": "instance-1",
    "addr": "http://localhost:8081",
    "model_id": "gpt2",
    "weight": 1
  }'
```

## Run Inference

```bash
curl -X POST http://localhost:8080/infer \
  -H "Content-Type: application/json" \
  -d '{
    "model_id": "gpt2",
    "input": {
      "prompt": "Hello, world!"
    }
  }'
```

## License

MIT