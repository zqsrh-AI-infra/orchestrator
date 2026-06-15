# ModelFlow Orchestrator

高性能模型编排服务，作为 API 网关与多个 Rust 推理引擎之间的网关层。

High-performance model orchestration service that acts as a gateway between API Gateway and multiple Rust-based inference engines.

## 特性 | Features

- **模型注册中心 (Model Registry)**: 线程安全的模型实例存储，支持动态注册
- **健康检查 (Health Check)**: 后台健康监控，自动故障转移
- **负载均衡 (Load Balancing)**: 最小请求调度算法，优化实例选择
- **推理客户端 (Inference Client)**: 带重试逻辑和连接池的 HTTP 客户端
- **可观测性 (Observability)**: Prometheus 指标端点监控

## 架构 | Architecture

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

## 快速开始 | Quick Start

### 前置要求 | Prerequisites

- Go 1.25+
- Docker & Docker Compose

### 构建 | Build

```bash
go mod download
go build -o orchestrator ./cmd/orchestrator
```

### 运行 | Run

```bash
./orchestrator
```

### Docker Compose

```bash
docker-compose up -d
```

## API 端点 | API Endpoints

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/metrics` | Prometheus 指标 |
| POST | `/infer` | 执行推理 |
| POST | `/internal/register` | 注册模型实例 |
| DELETE | `/internal/register/:id` | 注销实例 |
| GET | `/internal/instances` | 列出所有实例 |

## 配置 | Configuration

配置文件位于 `config.yaml`:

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

## 指标 | Metrics

| 指标 | 类型 | 描述 |
|------|------|------|
| `request_latency_seconds` | Histogram | 推理请求延迟 |
| `active_inference_tasks` | Gauge | 当前活动任务数 |
| `instance_error_total` | Counter | 实例错误总数 |
| `instance_healthy` | Gauge | 实例健康状态 |
| `registry_instances_total` | Gauge | 已注册实例总数 |

## 注册实例 | Register an Instance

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

## 执行推理 | Run Inference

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