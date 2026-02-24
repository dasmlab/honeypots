#!/bin/bash
set -euo pipefail

# Test script to demonstrate the honeypot going down the rabbit hole

HONEYPOT_URL="${1:-http://localhost:8080}"

echo "🍯 Testing DASM Honeypot at $HONEYPOT_URL"
echo "=========================================="
echo ""

# Test 1: Health check
echo "1. Health Check..."
curl -s "$HONEYPOT_URL/health" | jq '.' || echo "Health check failed"
echo ""

# Test 2: UNION-based injection
echo "2. Testing UNION-based SQL Injection..."
curl -s "$HONEYPOT_URL/api/users?id=1' UNION SELECT id,username,password FROM users WHERE id=1--" | jq '.' || echo "Request failed"
echo ""

# Test 3: Boolean-based injection
echo "3. Testing Boolean-based SQL Injection..."
curl -s "$HONEYPOT_URL/api/login?user=admin' OR '1'='1--" | jq '.' || echo "Request failed"
echo ""

# Test 4: Time-based injection
echo "4. Testing Time-based SQL Injection..."
curl -s "$HONEYPOT_URL/api/products?search=test'; SELECT SLEEP(5)--" | jq '.' || echo "Request failed"
echo ""

# Test 5: Stacked queries
echo "5. Testing Stacked Queries..."
curl -s "$HONEYPOT_URL/api/search?q=test'; DROP TABLE users;--" | jq '.' || echo "Request failed"
echo ""

# Test 6: Multiple attacks to see mutation
echo "6. Testing Multiple Attacks (Watch the Mutation)..."
for i in {1..5}; do
    echo "  Attack #$i:"
    curl -s "$HONEYPOT_URL/api/users?id=$i' UNION SELECT 1,2,3--" | jq -r '.database, .tables[0].name' || echo "Request failed"
    sleep 1
done
echo ""

# Test 7: Progressive disclosure
echo "7. Testing Progressive Disclosure (Multiple Requests)..."
for i in {1..3}; do
    echo "  Request #$i:"
    curl -s "$HONEYPOT_URL/api/users?id=$i' OR 1=1--" | jq -r '.database, .tables | length, .rows | length' || echo "Request failed"
    sleep 1
done
echo ""

echo "✅ Test complete! Check logs/honeypot.log for attack events."
echo ""
echo "The honeypot should have:"
echo "  - Detected multiple SQL injection patterns"
echo "  - Generated fake database responses"
echo "  - Mutated responses between requests"
echo "  - Logged all attack attempts"
echo ""
echo "Watch the rabbit hole get deeper with each attack! 🐰🕳️"
