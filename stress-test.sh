#!/bin/bash
set -euo pipefail

# Stress test script to try to "kill" the honeypot
# Tests: DDoS, memory exhaustion, CPU exhaustion, connection exhaustion

HONEYPOT_URL="${1:-http://localhost:8080}"
DURATION="${2:-1200}"  # 20 minutes default
LOG_FILE="stress-test.log"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "🔥 Starting Honeypot Stress Test" | tee -a "$LOG_FILE"
echo "Target: $HONEYPOT_URL" | tee -a "$LOG_FILE"
echo "Duration: ${DURATION}s (20 minutes)" | tee -a "$LOG_FILE"
echo "Start time: $(date)" | tee -a "$LOG_FILE"
echo "================================" | tee -a "$LOG_FILE"
echo ""

# Check if honeypot is up
if ! curl -s -f "$HONEYPOT_URL/health" > /dev/null 2>&1; then
    echo -e "${RED}❌ Honeypot is not responding!${NC}" | tee -a "$LOG_FILE"
    exit 1
fi

echo -e "${GREEN}✅ Honeypot is alive${NC}" | tee -a "$LOG_FILE"
echo ""

# Cleanup function
cleanup() {
    echo "" | tee -a "$LOG_FILE"
    echo "================================" | tee -a "$LOG_FILE"
    echo "🧹 Cleaning up..." | tee -a "$LOG_FILE"
    pkill -P $$ 2>/dev/null || true
    wait 2>/dev/null || true
    rm -rf "$COUNTER_DIR" 2>/dev/null || true
    echo "Cleanup complete" | tee -a "$LOG_FILE"
}

trap cleanup EXIT INT TERM

# Test counters (use files for shared state)
COUNTER_DIR=$(mktemp -d)
echo "0" > "$COUNTER_DIR/total"
echo "0" > "$COUNTER_DIR/success"
echo "0" > "$COUNTER_DIR/ratelimited"
echo "0" > "$COUNTER_DIR/errors"
START_TIME=$(date +%s)

# Counter functions (simple atomic increment using mkdir as lock)
inc_counter() {
    local file=$1
    local lock="$file.lock"
    
    # Simple lock using mkdir (atomic on most filesystems)
    while ! mkdir "$lock" 2>/dev/null; do
        sleep 0.001
    done
    
    local val=$(cat "$file" 2>/dev/null || echo "0")
    echo $((val + 1)) > "$file"
    rmdir "$lock"
}

# Function to make requests with different attack patterns
attack_pattern() {
    local pattern=$1
    local count=0
    local local_success=0
    local local_rate_limited=0
    local local_errors=0
    
    while [ $(($(date +%s) - START_TIME)) -lt $DURATION ]; do
        response=$(curl -s -w "\n%{http_code}" -G "$HONEYPOT_URL/api/users" \
            --data-urlencode "$pattern" \
            --max-time 5 \
            -o /dev/null 2>&1)
        
        http_code=$(echo "$response" | tail -1)
        
        case $http_code in
            200)
                local_success=$((local_success + 1))
                ;;
            429)
                local_rate_limited=$((local_rate_limited + 1))
                ;;
            *)
                local_errors=$((local_errors + 1))
                ;;
        esac
        
        count=$((count + 1))
        
        # Small delay to avoid overwhelming local system
        sleep 0.01
    done
    
    echo "$local_success $local_rate_limited $local_errors $count"
}

# Function for concurrent flood attack
flood_attack() {
    local num_workers=$1
    local requests_per_worker=$2
    local local_total=0
    local local_success=0
    local local_rate_limited=0
    local local_errors=0
    
    for i in $(seq 1 $num_workers); do
        (
            for j in $(seq 1 $requests_per_worker); do
                if [ $(($(date +%s) - START_TIME)) -ge $DURATION ]; then
                    break
                fi
                
                response=$(curl -s -w "\n%{http_code}" "$HONEYPOT_URL/api/users?id=$i' OR 1=1--" \
                    --max-time 2 \
                    -o /dev/null 2>&1)
                
                http_code=$(echo "$response" | tail -1)
                
                case $http_code in
                    200) local_success=$((local_success + 1)) ;;
                    429) local_rate_limited=$((local_rate_limited + 1)) ;;
                    *) local_errors=$((local_errors + 1)) ;;
                esac
                
                local_total=$((local_total + 1))
            done
        ) &
    done
    
    wait
    
    echo "$local_success $local_rate_limited $local_errors $local_total"
}

# Function to check honeypot health
check_health() {
    local response=$(curl -s -w "\n%{http_code}" "$HONEYPOT_URL/health" --max-time 2 2>&1)
    local http_code=$(echo "$response" | tail -1)
    
    if [ "$http_code" = "200" ]; then
        return 0
    else
        return 1
    fi
}

# Function to get metrics
get_metrics() {
    curl -s "$HONEYPOT_URL/metrics" 2>/dev/null | grep -E "^honeypot_" | head -20 || echo "Metrics unavailable"
}

# Log function
log() {
    echo "[$(date +%H:%M:%S)] $1" | tee -a "$LOG_FILE"
}

# Start stress test
log "Starting stress test phases..."

# Phase 1: Rapid fire single requests (30 seconds)
log "Phase 1: Rapid fire attacks (30s)"
PHASE1_END=$(($(date +%s) + 30))
while [ $(date +%s) -lt $PHASE1_END ]; do
    (
        response=$(curl -s -w "\n%{http_code}" -G "$HONEYPOT_URL/api/users" \
            --data-urlencode "id=1' UNION SELECT 1,2,3--" \
            --max-time 2 -o /dev/null 2>&1)
        http_code=$(echo "$response" | tail -1)
        case $http_code in
            200) inc_counter "$COUNTER_DIR/success" ;;
            429) inc_counter "$COUNTER_DIR/ratelimited" ;;
            *) inc_counter "$COUNTER_DIR/errors" ;;
        esac
        inc_counter "$COUNTER_DIR/total"
    ) &
    sleep 0.05
done
wait

# Phase 2: Concurrent flood (60 seconds)
log "Phase 2: Concurrent flood attack (60s)"
PHASE2_START=$(date +%s)
PHASE2_END=$((PHASE2_START + 60))
while [ $(date +%s) -lt $PHASE2_END ]; do
    for i in {1..50}; do
        (
            response=$(curl -s -w "\n%{http_code}" "$HONEYPOT_URL/api/users?id=$i' OR 1=1--" \
                --max-time 1 -o /dev/null 2>&1)
            http_code=$(echo "$response" | tail -1)
            case $http_code in
                200) inc_counter "$COUNTER_DIR/success" ;;
                429) inc_counter "$COUNTER_DIR/ratelimited" ;;
                *) inc_counter "$COUNTER_DIR/errors" ;;
            esac
            inc_counter "$COUNTER_DIR/total"
        ) &
    done
    sleep 0.1
    wait
done

# Phase 3: Mixed attack patterns (continuous)
log "Phase 3: Mixed attack patterns (until end)"
PHASE3_START=$(date +%s)
PHASE3_END=$((PHASE3_START + DURATION - ($(date +%s) - START_TIME)))

# Attack patterns to try
PATTERNS=(
    "id=1' UNION SELECT 1,2,3--"
    "id=1' OR '1'='1--"
    "id=1'; SELECT SLEEP(1)--"
    "id=1'; DROP TABLE users;--"
    "id=1' AND 1=1--"
    "id=1' AND 1=2--"
    "id=1'/**/OR/**/1=1--"
    "id=CHAR(49)+CHAR(39)+CHAR(79)+CHAR(82)+CHAR(32)+CHAR(49)+CHAR(61)+CHAR(49)"
)

pattern_idx=0
while [ $(($(date +%s) - START_TIME)) -lt $DURATION ]; do
    pattern="${PATTERNS[$pattern_idx]}"
    pattern_idx=$(((pattern_idx + 1) % ${#PATTERNS[@]}))
    
    # Launch multiple concurrent requests with this pattern
    for i in {1..20}; do
        (
            response=$(curl -s -w "\n%{http_code}" -G "$HONEYPOT_URL/api/users" \
                --data-urlencode "$pattern" \
                --max-time 3 \
                -o /dev/null 2>&1)
            http_code=$(echo "$response" | tail -1)
            
            case $http_code in
                200) inc_counter "$COUNTER_DIR/success" ;;
                429) inc_counter "$COUNTER_DIR/ratelimited" ;;
                *) inc_counter "$COUNTER_DIR/errors" ;;
            esac
            inc_counter "$COUNTER_DIR/total"
        ) &
    done
    
    sleep 0.2
    wait
done

# Final health check
log "Performing final health check..."
sleep 2

if check_health; then
    HEALTH_STATUS="${GREEN}✅ ALIVE${NC}"
else
    HEALTH_STATUS="${RED}❌ DEAD${NC}"
fi

# Get final metrics
log "Collecting final metrics..."
FINAL_METRICS=$(get_metrics)

# Read final counters
TOTAL_REQUESTS=$(cat "$COUNTER_DIR/total" 2>/dev/null || echo "0")
SUCCESSFUL_REQUESTS=$(cat "$COUNTER_DIR/success" 2>/dev/null || echo "0")
RATE_LIMITED=$(cat "$COUNTER_DIR/ratelimited" 2>/dev/null || echo "0")
ERRORS=$(cat "$COUNTER_DIR/errors" 2>/dev/null || echo "0")

# Calculate statistics
END_TIME=$(date +%s)
ELAPSED=$((END_TIME - START_TIME))
if [ "$TOTAL_REQUESTS" -gt 0 ]; then
    SUCCESS_RATE=$(awk "BEGIN {printf \"%.2f\", ($SUCCESSFUL_REQUESTS/$TOTAL_REQUESTS)*100}")
    RATE_LIMIT_RATE=$(awk "BEGIN {printf \"%.2f\", ($RATE_LIMITED/$TOTAL_REQUESTS)*100}")
else
    SUCCESS_RATE="0.00"
    RATE_LIMIT_RATE="0.00"
fi

# Print summary
echo "" | tee -a "$LOG_FILE"
echo "================================" | tee -a "$LOG_FILE"
echo "📊 STRESS TEST SUMMARY" | tee -a "$LOG_FILE"
echo "================================" | tee -a "$LOG_FILE"
echo "End time: $(date)" | tee -a "$LOG_FILE"
echo "Duration: ${ELAPSED}s" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"
echo "Honeypot Status: $HEALTH_STATUS" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"
echo "Request Statistics:" | tee -a "$LOG_FILE"
echo "  Total Requests: $TOTAL_REQUESTS" | tee -a "$LOG_FILE"
echo "  Successful (200): $SUCCESSFUL_REQUESTS ($SUCCESS_RATE%)" | tee -a "$LOG_FILE"
echo "  Rate Limited (429): $RATE_LIMITED ($RATE_LIMIT_RATE%)" | tee -a "$LOG_FILE"
echo "  Errors: $ERRORS" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"
if [ "$ELAPSED" -gt 0 ]; then
    RPS=$(awk "BEGIN {printf \"%.2f\", $TOTAL_REQUESTS/$ELAPSED}")
else
    RPS="0.00"
fi
echo "Requests/second: $RPS" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"
echo "Final Metrics:" | tee -a "$LOG_FILE"
echo "$FINAL_METRICS" | tee -a "$LOG_FILE"
echo "" | tee -a "$LOG_FILE"

if check_health; then
    echo -e "${GREEN}🎉 Honeypot survived the stress test!${NC}" | tee -a "$LOG_FILE"
    exit 0
else
    echo -e "${RED}💀 Honeypot was killed!${NC}" | tee -a "$LOG_FILE"
    exit 1
fi
