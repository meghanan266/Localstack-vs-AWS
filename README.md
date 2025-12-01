# Weather Cache System - Deployment Environment Analysis

A Go-based caching system demonstrating performance differences between local (LocalStack) and cloud (AWS) deployments.

## Project Overview

This project implements a weather data caching system with:
- **Go API Server** - RESTful API for weather data
- **Redis Cache** - In-memory caching layer
- **DynamoDB** - Persistent data storage
- **Performance Testing Tools** - Benchmarking and analysis utilities

## Architecture
```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│  Go API Server  │
│   (Port 8080)   │
└────────┬────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌────────┐ ┌──────────┐
│ Redis  │ │ DynamoDB │
│ Cache  │ │ Database │
└────────┘ └──────────┘
```

## Project Structure
```
weather-cache-system/
├── cmd/
│   ├── api/          # Main API server
│   ├── benchmark/    # Performance benchmark tool
│   ├── loadtest/     # Load testing tool
│   ├── coldbench/    # Cold cache benchmark tool
│   └── setup/        # Infrastructure setup tool
├── internal/
│   ├── cache/        # Redis cache implementation
│   ├── database/     # DynamoDB client
│   └── weather/      # Business logic & service layer
├── configs/          # Configuration management
├── bin/              # Compiled binaries
└── docs/             # Documentation
```

## Technologies Used

- **Language:** Go 1.25
- **Cache:** Redis 7
- **Database:** AWS DynamoDB
- **Local Testing:** LocalStack
- **Containerization:** Docker

## Deployment Environments

### 1. LocalStack (Local Development)
- DynamoDB running on LocalStack (localhost:4566)
- Redis running in Docker (localhost:6379)
- All services on local machine
- **Use Case:** Development, testing, CI/CD pipelines

### 2. AWS Cloud
- AWS DynamoDB (us-east-1)
- Redis running locally (simulating ElastiCache)
- Hybrid deployment
- **Use Case:** Production, scalable deployment

## Building the Project

### Prerequisites
- Go 1.25+
- Docker Desktop
- AWS CLI
- LocalStack

### Build All Tools
```bash
# Build API server
go build -o bin/weather-api.exe ./cmd/api

# Build testing tools
go build -o bin/loadtest.exe ./cmd/loadtest
go build -o bin/benchmark.exe ./cmd/benchmark
go build -o bin/coldbench.exe ./cmd/coldbench
go build -o bin/setup.exe ./cmd/setup
```

## Running the System

### LocalStack Deployment

1. Start LocalStack and Redis:
```bash
docker run -d --name localstack -p 4566:4566 -e SERVICES=dynamodb localstack/localstack:latest
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

2. Setup infrastructure:
```bash
.\bin\setup.exe -env local
```

3. Start API server:
```bash
set ENVIRONMENT=local
.\bin\weather-api.exe
```

### AWS Deployment

1. Configure AWS credentials (Learner Lab)

2. Setup infrastructure:
```bash
.\bin\setup.exe -env aws
```

3. Start API server:
```bash
set ENVIRONMENT=aws
set AWS_REGION=us-east-1
set DYNAMODB_TABLE=weather-data
.\bin\weather-api.exe
```

## Performance Testing

### Load Test
```bash
.\bin\loadtest.exe -requests 100
```

### Benchmark Test
```bash
.\bin\benchmark.exe -env local -iterations 5 -requests 100
.\bin\benchmark.exe -env aws -iterations 5 -requests 100
```

### Cold Cache Benchmark
```bash
.\bin\coldbench.exe -env local -iterations 5
.\bin\coldbench.exe -env aws -iterations 5
```

## API Endpoints

- `GET /health` - Health check
- `GET /weather/{city}` - Get weather data for a city
- `GET /metrics` - Get performance metrics
- `POST /metrics/reset` - Reset metrics

## Performance Results Summary

### Database Latency (Cold Cache)
| Environment | Avg Latency | Performance |
|------------|-------------|-------------|
| LocalStack | 158ms       | Baseline    |
| AWS        | 82ms        | **52% faster** |

### Throughput (Warm Cache)
| Environment | Requests/sec | Cache Hit Rate |
|------------|--------------|----------------|
| LocalStack | 271 req/s    | 100%          |
| AWS        | 281 req/s    | 100%          |

### Key Findings
1. **AWS DynamoDB is significantly faster** than LocalStack for database operations
2. **Cache provides ~50x speedup** over database queries
3. **LocalStack is excellent** for development but not production-representative
4. **Network latency** is minimal in LocalStack, higher in AWS

## When to Use Each Environment

### Use LocalStack When:
- ✅ Developing and testing locally
- ✅ Running CI/CD pipelines
- ✅ Cost is a concern (free)
- ✅ Need fast iteration cycles
- ❌ Need production-accurate performance metrics

### Use AWS When:
- ✅ Production deployments
- ✅ Need real performance characteristics
- ✅ Require AWS-specific features
- ✅ Need global distribution
- ❌ Budget constraints

## Author

Meghana Narayana