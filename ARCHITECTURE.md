# Architecture Deep Dive

## Network Topology Details

### Edge Router Configuration
- **Purpose**: Public-facing entry point
- **NAT Rules**: Forward specific ports (e.g., 80, 443, 3306, 5432) to HAProxy
- **Security**: Firewall rules to only allow expected protocols

### HAProxy (High Availability Proxy)
- **Role**: Load balancer and routing layer
- **Configuration**: Routes SQL injection attempts to honeypot container
- **Health Checks**: Monitors honeypot container availability
- **Logging**: Captures connection metadata before forwarding

### Isolated Host
- **Network Isolation**: Separate Docker network (`honeypot-isolated`)
- **No Outbound**: Container cannot initiate outbound connections
- **Resource Limits**: CPU and memory constraints to prevent abuse
- **Monitoring**: Log aggregation and metrics collection

### Honeypot Container
- **Ports**: Listens on 8080 (HTTP) and can simulate MySQL (3306), PostgreSQL (5432), etc.
- **Isolation**: Runs in isolated network, no access to real infrastructure
- **Persistence**: Logs written to mounted volumes

## Attack Flow

```
1. Attacker → Edge Router (Public IP:Port)
   ↓
2. Edge Router → HAProxy (Internal IP)
   ↓
3. HAProxy → Honeypot Container (Isolated Network)
   ↓
4. Honeypot Detects SQL Injection Pattern
   ↓
5. Response Generator Creates Fake Data
   ↓
6. Mutation Engine Adapts Response
   ↓
7. Logging System Records Everything
   ↓
8. Attacker Thinks They're Making Progress
   ↓
9. Loop Back to Step 4 (Endless Hole)
```

## Component Architecture

### 1. HTTP Server (Gorilla Mux)
- Handles multiple endpoints that simulate vulnerable applications
- `/api/users` - User lookup endpoint
- `/api/products` - Product search endpoint
- `/api/login` - Authentication endpoint
- `/health` - Health check endpoint

### 2. SQL Injection Detector
- Pattern matching against top 10 attack vectors
- Categorizes attack type (UNION, Boolean, Time-based, etc.)
- Extracts payloads and parameters

### 3. Response Generator
- Creates believable fake database responses
- Generates fake table structures
- Produces fake data rows
- Simulates database errors appropriately

### 4. Mutation Engine
- Periodically changes database names
- Rotates table structures
- Modifies response patterns
- Adapts to attacker behavior

### 5. Logging System
- Structured logging (JSON format)
- Attack metadata (IP, User-Agent, Payload, Timestamp)
- Performance metrics
- Threat intelligence export

## Data Flow

```
Incoming Request
    ↓
SQL Injection Detector
    ↓
Attack Pattern Classifier
    ↓
Response Generator (with Mutation)
    ↓
Fake Database Response
    ↓
Logging System
    ↓
Threat Intelligence Export
```

## Security Considerations

### Container Security
- Non-root user execution
- Minimal base image (Alpine)
- No unnecessary packages
- Read-only filesystem where possible

### Network Security
- Isolated Docker network
- No outbound internet access
- Rate limiting per IP
- Connection timeout handling

### Logging Security
- Sensitive data sanitization
- Log rotation and retention policies
- Encrypted log storage (optional)
- Access control for log files

## Performance Targets

- **Concurrent Connections**: 1000+
- **Response Time**: < 100ms (to maintain illusion)
- **Memory Usage**: < 512MB per container
- **CPU Usage**: < 50% under normal load
- **Log Throughput**: 10,000+ events/second

## Scalability

- Horizontal scaling via HAProxy
- Multiple honeypot containers behind load balancer
- Shared logging backend (optional)
- Distributed rate limiting (optional)

## Monitoring & Observability

- Health check endpoint
- Prometheus metrics (optional)
- Structured logging for analysis
- Attack pattern dashboards
- Alerting on suspicious patterns
