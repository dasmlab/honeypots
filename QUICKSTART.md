# Quick Start Guide

## Prerequisites

- Go 1.26 or later
- Docker and Docker Compose
- Make (optional, but recommended)

## Quick Start

### Option 1: Using Docker (Recommended)

```bash
# Build and run the container
make docker-run

# View logs
make logs

# Stop the container
make docker-stop
```

### Option 2: Local Development

```bash
# Download dependencies
make deps

# Build the binary
make build

# Run locally
make run
```

## Project Structure

```
dasm-honeypot/
├── cmd/
│   └── honeypot/          # Main application entry point
├── internal/
│   ├── detector/          # SQL injection pattern detection
│   ├── generator/          # Fake database response generation
│   ├── mutation/           # Self-mutating engine
│   ├── logger/             # Logging system
│   └── server/             # HTTP server implementation
├── pkg/
│   ├── config/             # Configuration management
│   └── models/             # Data models
├── data/
│   ├── attack_patterns.json    # Top 10 SQL injection patterns
│   └── database_names.json      # Enticing database names
├── Dockerfile              # Container build file
├── docker-compose.yml      # Docker Compose configuration
├── Makefile               # Build automation
└── README.md              # Main documentation
```

## Configuration

The honeypot can be configured via environment variables:

- `PORT`: Server port (default: 8080)
- `LOG_LEVEL`: Logging level (default: info)
- `RATE_LIMIT`: Requests per minute per IP (default: 100)

## Testing the Honeypot

Once running, you can test it with:

```bash
# Test UNION-based injection
curl "http://localhost:8080/api/users?id=1' UNION SELECT 1,2,3--"

# Test boolean-based injection
curl "http://localhost:8080/api/login?user=admin' OR '1'='1--"

# Health check
curl "http://localhost:8080/health"
```

## Network Topology Setup

### 1. Edge Router Configuration

Configure NAT rules to forward traffic to HAProxy:

```
Public IP:Port → HAProxy Internal IP:Port
```

### 2. HAProxy Configuration

Create `haproxy.cfg`:

```haproxy
global
    log stdout local0

defaults
    mode http
    timeout connect 5000ms
    timeout client 50000ms
    timeout server 50000ms

frontend http_front
    bind *:80
    default_backend honeypot_backend

backend honeypot_backend
    server honeypot1 honeypot:8080 check
```

### 3. Docker Network

The honeypot runs in an isolated network:

```bash
docker network create honeypot-isolated
```

## Monitoring

### View Logs

```bash
# Docker logs
make logs

# Or directly
docker-compose logs -f

# Local logs
tail -f logs/honeypot.log
```

### Attack Statistics

Logs are written in JSON format for easy parsing:

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "ip": "192.168.1.100",
  "attack_type": "union",
  "payload": "' UNION SELECT 1,2,3--",
  "endpoint": "/api/users",
  "user_agent": "sqlmap/1.7.0"
}
```

## Development Workflow

1. **Make changes** to the code
2. **Test locally**: `make test`
3. **Build**: `make build`
4. **Run**: `make run`
5. **Docker test**: `make docker-build && make docker-run`

## Next Steps

1. Read [README.md](README.md) for full documentation
2. Review [ARCHITECTURE.md](ARCHITECTURE.md) for system design
3. Check [BUILD_PLAN.md](BUILD_PLAN.md) for implementation roadmap
4. See [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for project inspiration

## Troubleshooting

### Container won't start
- Check Docker is running: `docker ps`
- Verify port 8080 is available
- Check logs: `docker-compose logs`

### No attacks detected
- Verify network routing
- Check firewall rules
- Ensure HAProxy is forwarding correctly

### High resource usage
- Adjust rate limiting
- Reduce concurrent connection limits
- Check for resource leaks in logs

## Support

For issues, questions, or contributions, please refer to the main README.md.

---

*Happy trapping! 🍯*
