# Architecture Diagram

## System Architecture
```
                                    ┌─────────────────┐
                                    │   HTTP Client   │
                                    └────────┬────────┘
                                             │
                                             │ HTTP Request
                                             │ GET /weather/{city}
                                             ▼
                        ┌────────────────────────────────────┐
                        │      Go API Server (Port 8080)     │
                        │  ┌──────────────────────────────┐  │
                        │  │   Weather Service Layer      │  │
                        │  │  - Request handling          │  │
                        │  │  - Metrics collection        │  │
                        │  │  - Cache/DB coordination     │  │
                        │  └──────────────────────────────┘  │
                        └────────┬───────────────────┬───────┘
                                 │                   │
                    ┌────────────┤                   ├───────────────┐
                    │            │                   │               │
                    ▼            ▼                   ▼               ▼
         ┌─────────────┐  ┌──────────┐    ┌──────────────┐  ┌─────────┐
         │ Cache Check │  │  Metrics │    │ Cache Write  │  │ Response│
         └──────┬──────┘  └──────────┘    └──────────────┘  └─────────┘
                │
         ┌──────┴──────┐
         │             │
    Cache Hit     Cache Miss
         │             │
         ▼             ▼
    ┌────────┐   ┌──────────┐
    │ Redis  │   │ DynamoDB │
    │ 6379   │   │ Database │
    └────────┘   └──────────┘
         │             │
         │             └─────► Store in Cache
         │                           │
         └───────────────────────────┘
                     │
                     ▼
              Return to Client
```

## Deployment Environments

### LocalStack Environment
```
┌─────────────────────────────────────┐
│      Developer Machine (Windows)     │
│                                      │
│  ┌────────────────────────────────┐ │
│  │     Go API Server              │ │
│  │     localhost:8080             │ │
│  └──────────┬───────────┬─────────┘ │
│             │           │            │
│    ┌────────┴─────┐ ┌──┴─────────┐  │
│    │ Redis Docker │ │ LocalStack │  │
│    │ Port: 6379   │ │ Port: 4566 │  │
│    │              │ │            │  │
│    │ - Fast       │ │ - DynamoDB │  │
│    │ - Local      │ │ - Local    │  │
│    └──────────────┘ └────────────┘  │
│                                      │
│  Network: Localhost (no latency)    │
└─────────────────────────────────────┘
```

### AWS Environment
```
┌─────────────────────────────────────────────────────┐
│            Hybrid Deployment                         │
│                                                      │
│  ┌─────────────────────────────────────┐            │
│  │   Developer Machine (Windows)        │            │
│  │                                      │            │
│  │  ┌────────────────────────────────┐ │            │
│  │  │     Go API Server              │ │            │
│  │  │     localhost:8080             │ │            │
│  │  └──────────┬───────────┬─────────┘ │            │
│  │             │           │            │            │
│  │    ┌────────┴─────┐    │            │            │
│  │    │ Redis Docker │    │            │            │
│  │    │ Port: 6379   │    │            │            │
│  │    │              │    │            │            │
│  │    │ - Fast       │    │            │            │
│  │    │ - Local      │    │            │            │
│  │    └──────────────┘    │            │            │
│  └────────────────────────┼────────────┘            │
│                           │                         │
│                           │ Internet                │
│                           │                         │
│                  ┌────────┴─────────┐               │
│                  │                  │               │
│                  │   AWS Cloud      │               │
│                  │   us-east-1      │               │
│                  │                  │               │
│                  │  ┌────────────┐  │               │
│                  │  │ DynamoDB   │  │               │
│                  │  │            │  │               │
│                  │  │ - Managed  │  │               │
│                  │  │ - Scalable │  │               │
│                  │  │ - Network  │  │               │
│                  │  │   Latency  │  │               │
│                  │  └────────────┘  │               │
│                  └──────────────────┘               │
└─────────────────────────────────────────────────────┘
```

## Data Flow

### Cache Hit Flow (Fast Path)
1. Client sends request → API Server
2. API checks Redis cache
3. **Cache Hit** → Return data immediately
4. Response time: ~3ms

### Cache Miss Flow (Slow Path)
1. Client sends request → API Server
2. API checks Redis cache
3. **Cache Miss** → Query DynamoDB
   - LocalStack: ~158ms average
   - AWS: ~82ms average
4. Store result in Redis (TTL: 5 minutes)
5. Return data to client
6. Next request for same city will be cache hit

## Key Components

### 1. Go API Server (`cmd/api/main.go`)
- HTTP server using gorilla/mux
- Handles routing and request processing
- Coordinates between cache and database
- Collects performance metrics

### 2. Redis Cache (`internal/cache/redis.go`)
- In-memory key-value store
- TTL: 300 seconds (5 minutes)
- Handles serialization/deserialization
- Connection pooling

### 3. DynamoDB (`internal/database/dynamodb.go`)
- NoSQL database
- Partition key: city (string)
- Stores weather data with timestamp
- Auto-scaling in AWS

### 4. Weather Service (`internal/weather/service.go`)
- Business logic layer
- Cache-aside pattern implementation
- Metrics collection
- Mock data generation

## Performance Monitoring

### Metrics Collected
- Cache hits / misses
- Cache hit rate (%)
- Database query count
- Total response time
- Cache operation time
- Database operation time
- Requests per second
- Average latency