# Weather Cache System: Deployment Environment Analysis

**Author:** Meghana Narayana  
**GitHub Repository:** https://github.com/meghanan266/Localstack-vs-AWS

---

## Executive Summary

This report presents a comprehensive analysis of deployment environment performance for a production-grade caching system implemented in Go. The system was deployed in two environments: LocalStack (local development) and AWS (cloud production), with systematic performance benchmarking to determine optimal use cases for each.

**Key Findings:**
- AWS DynamoDB demonstrated **52% faster** database query performance (82ms vs 158ms)
- Cache layer provided **~50x performance improvement** over direct database access
- LocalStack is ideal for development but does not represent production performance accurately
- Cache hit rates of 93-100% were consistently achieved across both environments

---

## 1. Introduction

### 1.1 Project Overview

Modern distributed systems require careful consideration of deployment environments. This project implements a weather data caching system to analyze performance characteristics across different deployment scenarios.

**System Components:**
- Go-based REST API server
- Redis in-memory cache
- DynamoDB NoSQL database
- Custom Go benchmarking tools

### 1.2 Motivation

Understanding the performance implications of local vs. cloud deployments is critical for:
- **Development teams** choosing local testing strategies
- **DevOps engineers** optimizing CI/CD pipelines
- **Architects** making infrastructure decisions
- **Cost analysts** evaluating cloud vs. local resource usage

### 1.3 Research Questions

1. How does LocalStack DynamoDB performance compare to AWS DynamoDB?
2. What is the performance impact of caching in each environment?
3. When should teams use LocalStack vs. AWS for testing and development?
4. What metrics are most meaningful for comparing deployment environments?

---

## 2. System Architecture

### 2.1 High-Level Design

The system implements a **cache-aside pattern** where:
1. Client requests weather data for a city
2. API checks Redis cache first (fast path)
3. On cache miss, queries DynamoDB (slow path)
4. Result is stored in cache for 5 minutes
5. Response returned to client
```
Client → API Server → Redis Cache → DynamoDB
                 ↓
            Metrics Collection
```

### 2.2 Technology Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|---------|
| Backend | Go | 1.25 | API server & tools |
| Cache | Redis | 7-alpine | In-memory caching |
| Database | DynamoDB | - | Persistent storage |
| Local Testing | LocalStack | Latest | AWS simulation |
| Containerization | Docker | 27.3.1 | Service orchestration |

### 2.3 Implementation Details

**Go Packages Structure:**
```
cmd/
├── api/          # Main HTTP server (gorilla/mux)
├── benchmark/    # Performance benchmarking tool
├── loadtest/     # Load generation utility
├── coldbench/    # Cold cache testing
└── setup/        # Infrastructure provisioning

internal/
├── cache/        # Redis client (go-redis/v9)
├── database/     # DynamoDB client (aws-sdk-go-v2)
└── weather/      # Business logic & metrics
```

**Key Design Decisions:**
- **Cache-aside pattern** for explicit control over caching logic
- **5-minute TTL** balancing freshness and cache efficiency
- **Custom metrics collection** for detailed performance analysis
- **Stateless API** enabling horizontal scaling

---

## 3. Deployment Environments

### 3.1 LocalStack Environment

**Configuration:**
```
Environment: Local Development Machine (Windows 11)
DynamoDB: LocalStack on localhost:4566
Redis: Docker container on localhost:6379
Network: Loopback (no network latency)
Resources: Shared with host OS
```

**Characteristics:**
- ✅ **Fast iteration cycles** - No cloud deployment time
- ✅ **Zero cloud costs** - All resources local
- ✅ **Consistent environment** - No external dependencies
- ✅ **Offline development** - No internet required
- ❌ **Not production-representative** - Different performance profile
- ❌ **Limited scalability testing** - Single machine constraints

### 3.2 AWS Environment

**Configuration:**
```
Environment: AWS Learner Lab (us-east-1)
DynamoDB: AWS DynamoDB (managed service)
Redis: Docker container on localhost:6379 (simulating ElastiCache)
Network: Internet connection to AWS
Resources: AWS managed infrastructure
```

**Characteristics:**
- ✅ **Production-representative performance** - Real AWS services
- ✅ **True cloud characteristics** - Network latency, managed services
- ✅ **Scalability testing** - Can test auto-scaling
- ✅ **Real-world metrics** - Accurate performance data
- ❌ **Costs incurred** - AWS charges apply
- ❌ **Slower iteration** - Deployment and propagation time

### 3.3 Hybrid Approach

In this analysis, we used a **hybrid deployment** for AWS:
- **DynamoDB**: Real AWS managed service (cloud)
- **Redis**: Local Docker container (local)

This approach isolates DynamoDB performance differences while maintaining consistent cache performance across tests.

---

## 4. Performance Analysis

### 4.1 Methodology

**Test Design:**
- **Warm Cache Test**: Measure throughput with 93-100% cache hit rates
- **Cold Cache Test**: Measure database performance with 100% cache misses
- **Iterations**: 3-5 runs per test to ensure statistical validity
- **Load**: 50-100 requests per iteration
- **Cities**: 8-10 unique cities for realistic data distribution

**Metrics Collected:**
1. Requests per second (throughput)
2. Average latency (milliseconds)
3. Cache hit rate (percentage)
4. Cache operation time
5. Database operation time
6. Total response time

### 4.2 Cold Cache Performance (Database-Heavy)

Testing with forced cache misses to measure pure database performance:

| Metric | LocalStack | AWS | Difference |
|--------|-----------|-----|------------|
| **Avg DB Latency** | 158ms | 82ms | **AWS 52% faster** |
| Min Latency | 92ms | 60ms | -35% |
| Max Latency | 385ms | 367ms | -5% |
| Std Deviation | 47ms | 45ms | Similar variance |

**Analysis:**
- AWS DynamoDB significantly outperforms LocalStack
- LocalStack has higher average latency due to emulation overhead
- Real AWS benefits from optimized infrastructure
- Variance is similar, indicating consistent behavior

### 4.3 Warm Cache Performance (Cache-Heavy)

Testing with high cache hit rates (93-100%):

| Metric | LocalStack | AWS | Difference |
|--------|-----------|-----|------------|
| **Throughput** | 271 req/s | 281 req/s | AWS 4% faster |
| **Avg Latency** | 3.67ms | 3.00ms | AWS 18% faster |
| Cache Hit Rate | 100% | 100% | Equal |
| Cache Time | 114ms (total) | 123ms (total) | Similar |

**Analysis:**
- With caching, performance difference narrows
- Both environments handle cache efficiently
- Slight AWS advantage due to better overall system performance
- Cache provides 40-50x speedup over database queries

### 4.4 Load Test Results

Single iteration load test (50 requests):

| Environment | RPS | Cache Hit Rate | Total Time | Cache Time | DB Time |
|------------|-----|----------------|------------|------------|---------|
| LocalStack | 36.4 | 84% | 1264ms | 78ms | 491ms |
| AWS | 200.6 | 100% | 112ms | 98ms | 0ms |

**Note:** AWS test benefited from pre-warmed cache, showing optimal performance.

### 4.5 Performance Visualization

**Database Latency Distribution (Cold Cache):**
```
LocalStack DynamoDB:
Min: 92ms  |████░░░░░░░░░░░░░░░░░░░|
Avg: 158ms |████████████░░░░░░░░░░░|
Max: 385ms |████████████████████████|

AWS DynamoDB:
Min: 60ms  |███░░░░░░░░░░░░░░░░░░░░|
Avg: 82ms  |██████░░░░░░░░░░░░░░░░░|
Max: 367ms |████████████████████████|
```

**Throughput Comparison (Warm Cache):**
```
Requests per Second:

LocalStack: 271 |████████████████████████░░░|
AWS:        281 |██████████████████████████░|
                 0    50   100  150  200  250  300
```

---

## 5. Key Findings and Recommendations

### 5.1 When to Use LocalStack

**Recommended For:**
1. **Local development** - Fast iteration without cloud costs
2. **CI/CD pipelines** - Automated testing in build systems
3. **Unit/integration testing** - Isolated test environments
4. **Learning/experimentation** - Risk-free AWS API exploration
5. **Offline development** - Work without internet connectivity

**Not Recommended For:**
1. Performance benchmarking
2. Load testing with production-like metrics
3. Capacity planning
4. Final pre-production validation

### 5.2 When to Use AWS

**Recommended For:**
1. **Production deployments** - Real user-facing applications
2. **Performance testing** - Accurate latency and throughput metrics
3. **Capacity planning** - Understanding real resource needs
4. **Load testing** - Realistic stress testing
5. **Pre-production validation** - Final checks before launch

**Cost Considerations:**
- Use AWS during business hours for testing
- Leverage free tier when possible
- Use AWS Learner Lab for education
- Monitor costs with AWS Cost Explorer

### 5.3 Best Practices

**Hybrid Development Workflow:**
1. **Develop locally** with LocalStack (fast iteration)
2. **Test locally** with automated test suites
3. **Validate on AWS** before major releases
4. **Monitor production** with real AWS metrics
5. **Benchmark periodically** to catch regressions

**Metrics Strategy:**
- **Development**: Focus on functionality, not performance
- **Staging**: Collect preliminary performance data
- **Production**: Comprehensive monitoring and alerting

### 5.4 Cache Strategy Insights

**Findings:**
- Cache hit rates of 90%+ dramatically improve performance
- 5-minute TTL balances freshness with efficiency
- Cache-aside pattern provides flexibility
- Redis performance is consistent across environments

**Recommendations:**
- Implement caching early in development
- Monitor cache hit rates in production
- Adjust TTL based on data volatility
- Consider write-through caching for write-heavy workloads

---

## 6. Conclusions

### 6.1 Summary

This analysis demonstrated significant performance differences between LocalStack and AWS deployments:

1. **AWS DynamoDB is 52% faster** than LocalStack for database operations
2. **Caching is critical** for production performance (40-50x improvement)
3. **LocalStack is valuable** for development but not performance testing
4. **Hybrid workflows** combining both environments are optimal

---

## Appendix : Running the Benchmarks

### LocalStack Setup
```bash
docker run -d --name localstack -p 4566:4566 localstack/localstack
docker run -d --name redis -p 6379:6379 redis:7-alpine
.\bin\setup.exe -env local
set ENVIRONMENT=local
.\bin\weather-api.exe
```

### AWS Setup
```bash
# Configure AWS credentials
.\bin\setup.exe -env aws
set ENVIRONMENT=aws
.\bin\weather-api.exe
```

### Run Benchmarks
```bash
.\bin\benchmark.exe -env local -iterations 5
.\bin\benchmark.exe -env aws -iterations 5
.\bin\coldbench.exe -env local -iterations 5
.\bin\coldbench.exe -env aws -iterations 5
```
---

**End of Report**