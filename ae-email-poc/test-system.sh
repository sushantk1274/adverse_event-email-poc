#!/bin/bash

# AE Email POC - Automated Testing Script
# Run this after starting the server (./start.sh)

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "================================================"
echo "🧪 AE Email POC - Automated Testing"
echo "================================================"
echo ""

# Function to test endpoint
test_endpoint() {
    local name=$1
    local method=$2
    local endpoint=$3
    local data=$4

    echo -n "Testing: $name... "

    if [ "$method" = "GET" ]; then
        response=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL$endpoint")
    else
        response=$(curl -s -o /dev/null -w "%{http_code}" -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data")
    fi

    if [ "$response" = "200" ] || [ "$response" = "202" ]; then
        echo -e "${GREEN}✓ PASS${NC} (HTTP $response)"
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} (HTTP $response)"
        return 1
    fi
}

# Check if server is running
echo -n "Checking if server is running... "
if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Server is running${NC}"
else
    echo -e "${RED}✗ Server is not running!${NC}"
    echo "Please start the server first: ./start.sh"
    exit 1
fi
echo ""

# Test counter
passed=0
failed=0

echo "================================================"
echo "Running Basic API Tests"
echo "================================================"
echo ""

# Test 1: Health Check
if test_endpoint "Health check" "GET" "/health"; then
    ((passed++))
else
    ((failed++))
fi

# Test 2: API Documentation
if test_endpoint "API documentation" "GET" "/"; then
    ((passed++))
else
    ((failed++))
fi

# Test 3: Query sent emails
if test_endpoint "List sent emails" "GET" "/api/sent-emails"; then
    ((passed++))
else
    ((failed++))
fi

# Test 4: Query received emails
if test_endpoint "List received emails" "GET" "/api/received-emails"; then
    ((passed++))
else
    ((failed++))
fi

# Test 5: Query adverse events
if test_endpoint "List adverse events" "GET" "/api/adverse-events"; then
    ((passed++))
else
    ((failed++))
fi

# Test 6: List cases
if test_endpoint "List cases" "GET" "/api/cases"; then
    ((passed++))
else
    ((failed++))
fi

echo ""
echo "================================================"
echo "Running Email Sending Tests"
echo "================================================"
echo ""

# Test 7: Send simple email
email_data='{
  "subject": "Automated Test Email",
  "body": "<h1>Test Email</h1><p>This is an automated test from test-system.sh</p>"
}'

if test_endpoint "Send email" "POST" "/api/send-email" "$email_data"; then
    ((passed++))
    echo -e "${YELLOW}ℹ Check Gmail inbox: ksushantvmc@gmail.com${NC}"
else
    ((failed++))
fi

echo ""
echo "================================================"
echo "MongoDB Verification"
echo "================================================"
echo ""

echo -n "Checking MongoDB collections... "
if command -v mongosh &> /dev/null; then
    collections=$(mongosh ae_email_poc --quiet --eval "db.getCollectionNames()" 2>/dev/null)
    if echo "$collections" | grep -q "sent_emails"; then
        echo -e "${GREEN}✓ Collections exist${NC}"

        echo -n "  - sent_emails count: "
        count=$(mongosh ae_email_poc --quiet --eval "db.sent_emails.countDocuments()" 2>/dev/null)
        echo "$count"

        echo -n "  - received_emails count: "
        count=$(mongosh ae_email_poc --quiet --eval "db.received_emails.countDocuments()" 2>/dev/null)
        echo "$count"

        echo -n "  - adverse_events count: "
        count=$(mongosh ae_email_poc --quiet --eval "db.adverse_events.countDocuments()" 2>/dev/null)
        echo "$count"
    else
        echo -e "${RED}✗ Collections not found${NC}"
    fi
elif command -v mongo &> /dev/null; then
    collections=$(mongo ae_email_poc --quiet --eval "db.getCollectionNames()" 2>/dev/null)
    if echo "$collections" | grep -q "sent_emails"; then
        echo -e "${GREEN}✓ Collections exist${NC}"
    else
        echo -e "${RED}✗ Collections not found${NC}"
    fi
else
    echo -e "${YELLOW}⚠ mongosh/mongo not found, skipping${NC}"
fi

echo ""
echo "================================================"
echo "Test Summary"
echo "================================================"
echo ""
echo -e "Passed: ${GREEN}$passed${NC}"
echo -e "Failed: ${RED}$failed${NC}"
echo ""

if [ $failed -eq 0 ]; then
    echo -e "${GREEN}✓ All tests passed!${NC}"
    echo ""
    echo "Next steps:"
    echo "1. Check Gmail inbox: ksushantvmc@gmail.com"
    echo "2. Reply to the test email to test thread matching"
    echo "3. Wait 5-10 seconds and check server logs"
    echo "4. Query case data:"
    echo "   curl http://localhost:8080/api/cases"
    echo "   curl http://localhost:8080/api/case/<case_id>"
    exit 0
else
    echo -e "${RED}✗ Some tests failed${NC}"
    echo ""
    echo "Check the server logs for errors"
    exit 1
fi
