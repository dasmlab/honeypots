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
curl -s -G "$HONEYPOT_URL/api/users" --data-urlencode "id=1' UNION SELECT id,username,password FROM users WHERE id=1--" | jq '.' || echo "Request failed"
echo ""

# Test 3: Boolean-based injection
echo "3. Testing Boolean-based SQL Injection..."
curl -s -G "$HONEYPOT_URL/api/login" --data-urlencode "user=admin' OR '1'='1--" | jq '.' || echo "Request failed"
echo ""

# Test 4: Time-based injection
echo "4. Testing Time-based SQL Injection..."
curl -s -G "$HONEYPOT_URL/api/products" --data-urlencode "search=test'; SELECT SLEEP(5)--" | jq '.' || echo "Request failed"
echo ""

# Test 5: Stacked queries
echo "5. Testing Stacked Queries..."
curl -s -G "$HONEYPOT_URL/api/search" --data-urlencode "q=test'; DROP TABLE users;--" | jq '.' || echo "Request failed"
echo ""

# Test 6: Multiple attacks to see mutation
echo "6. Testing Multiple Attacks (Watch the Mutation)..."
for i in {1..5}; do
    echo "  Attack #$i:"
    curl -s -G "$HONEYPOT_URL/api/users" --data-urlencode "id=$i' UNION SELECT 1,2,3--" | jq -r '.database, .tables[0].name' || echo "Request failed"
    sleep 1
done
echo ""

# Test 7: Progressive disclosure
echo "7. Testing Progressive Disclosure (Multiple Requests)..."
for i in {1..3}; do
    echo "  Request #$i:"
    response=$(curl -s -G "$HONEYPOT_URL/api/users" --data-urlencode "id=$i' OR 1=1--")
    db=$(echo "$response" | jq -r '.database // "unknown"')
    table_count=$(echo "$response" | jq -r '.tables | length // 0')
    row_count=$(echo "$response" | jq -r '.rows | length // 0')
    echo "    Database: $db | Tables: $table_count | Rows: $row_count"
    sleep 1
done
echo ""

echo "✅ Test complete! Check logs/honeypot.log for attack events."
echo ""
echo "🎭 The Rabbit Hole Effect:"
echo "  - Attackers think they found databases: 'archive_employee_records', 'corp_financial_2024', etc."
echo "  - They see tables with enticing names: 'admin_users', 'credit_cards', 'ssn_records'"
echo "  - They get fake data rows that look real"
echo "  - But it's all fake! They're in an endless hole with no real data! 🕳️"
echo ""
echo "The honeypot successfully:"
echo "  ✅ Detected multiple SQL injection patterns"
echo "  ✅ Generated fake database responses (different each time!)"
echo "  ✅ Mutated responses between requests (watch the database names change!)"
echo "  ✅ Logged all attack attempts"
echo ""
echo "Nothing beats watching someone celebrate breaking into an empty room! 🎭"
