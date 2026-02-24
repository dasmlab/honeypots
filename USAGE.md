# Quick Usage Guide

## Build and Run Locally

```bash
# Build the Docker image
./buildme.sh

# Run locally
./runme-local.sh

# The honeypot will be available at http://localhost:8080
```

## Test the Honeypot

```bash
# Run the test script to see it in action
./test-honeypot.sh

# Or test manually
curl "http://localhost:8080/api/users?id=1' UNION SELECT 1,2,3--"
```

## Watch the Logs

```bash
# View logs in real-time
tail -f logs/honeypot.log

# Or if running in Docker
docker logs -f dasm-honeypot-local-instance
```

## What Happens

1. **Attack Detection**: The honeypot detects SQL injection patterns in requests
2. **Response Generation**: It generates fake database responses with enticing names
3. **Mutation**: Responses mutate over time to keep attackers engaged
4. **Logging**: All attacks are logged with full details
5. **Endless Hole**: Attackers think they're making progress, but they're in an infinite loop

## Example Attack Flow

```bash
# First attack - discovers a database
curl "http://localhost:8080/api/users?id=1' UNION SELECT 1,2,3--"
# Response: {"database":"prod_customer_data","tables":[...]}

# Second attack - sees different database (mutation!)
curl "http://localhost:8080/api/users?id=2' UNION SELECT 1,2,3--"
# Response: {"database":"corp_financial_2024","tables":[...]}

# Third attack - more data revealed (progressive disclosure)
curl "http://localhost:8080/api/users?id=3' UNION SELECT 1,2,3--"
# Response: {"database":"...","tables":[...],"rows":[...]}
```

## Endpoints

- `GET /health` - Health check
- `GET /api/users?id=...` - User lookup (vulnerable endpoint)
- `GET /api/products?search=...` - Product search (vulnerable endpoint)
- `GET /api/login?user=...` - Login endpoint (vulnerable endpoint)
- `GET /api/search?q=...` - Search endpoint (vulnerable endpoint)
- `*` - Catch-all (all requests are analyzed)

## Configuration

Environment variables:
- `PORT` - Server port (default: 8080)
- `LOG_LEVEL` - Logging level (default: info)
- `RATE_LIMIT` - Requests per minute per IP (default: 100)

## Stop the Container

```bash
docker stop dasm-honeypot-local-instance
docker rm dasm-honeypot-local-instance
```

---

**Enjoy watching attackers go down the rabbit hole!** 🐰🕳️
