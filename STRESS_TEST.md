# Stress Test Documentation

## Overview

The `stress-test.sh` script is designed to test the honeypot's resilience against various attack scenarios, attempting to exhaust resources within a 20-minute period.

## Test Phases

### Phase 1: Rapid Fire (30 seconds)
- Single-threaded rapid requests
- Tests basic rate limiting
- ~600 requests

### Phase 2: Concurrent Flood (60 seconds)
- 50 concurrent requests per iteration
- Tests connection handling
- ~30,000 requests

### Phase 3: Mixed Attack Patterns (Remaining time)
- Multiple attack patterns in rotation
- 20 concurrent requests per pattern
- Tests memory, CPU, and resource limits
- Continuous until time limit

## Attack Patterns Tested

1. UNION-based injection
2. Boolean-based injection
3. Time-based injection
4. Stacked queries
5. Comment-based bypass
6. Encoding-based bypass
7. Various SQL injection variations

## What It Tests

- **Rate Limiting**: Can the honeypot handle excessive requests?
- **Memory Exhaustion**: Does it leak memory or grow unbounded?
- **CPU Exhaustion**: Can it handle concurrent requests?
- **Connection Exhaustion**: Does it handle many simultaneous connections?
- **Disk Exhaustion**: Does logging cause disk issues?
- **Resource Cleanup**: Does it properly clean up old entries?

## Usage

```bash
# Default: 20 minutes (1200 seconds)
./stress-test.sh

# Custom duration (in seconds)
./stress-test.sh http://localhost:8080 600  # 10 minutes

# Custom URL
./stress-test.sh http://honeypot.example.com:8080
```

## Output

The script logs to `stress-test.log` and provides:
- Real-time phase updates
- Final summary with statistics
- Honeypot health status
- Request statistics
- Final Prometheus metrics

## Success Criteria

The honeypot "survives" if:
- Health endpoint still responds after stress test
- Metrics endpoint still accessible
- No memory leaks (check with `docker stats`)
- Logs are properly rotated
- Rate limiting is working

## Monitoring During Test

```bash
# Watch container stats
docker stats dasm-honeypot-local-instance

# Watch logs
docker logs -f dasm-honeypot-local-instance

# Check metrics
watch -n 1 'curl -s http://localhost:8080/metrics | grep honeypot_attack'
```

## Expected Behavior

A well-protected honeypot should:
- ✅ Rate limit excessive requests (429 responses)
- ✅ Maintain health endpoint availability
- ✅ Keep memory usage stable
- ✅ Rotate logs to prevent disk bloat
- ✅ Clean up old IP entries
- ✅ Continue responding to legitimate requests

## Failure Indicators

The honeypot may be "killed" if:
- Health endpoint stops responding
- Container crashes or restarts
- Memory usage grows unbounded
- Disk fills up
- CPU pegged at 100%
- Connection timeouts
