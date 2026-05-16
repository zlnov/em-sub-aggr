#!/bin/bash

set -e

BASE="http://localhost:8080"

echo "1. Create subscription"
SUB_ID=$(curl -s -f -X POST $BASE/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Litres",
    "price": 500,
    "user_id": "11111111-1111-1111-1111-111111111111",
    "start_date": "01-2025",
    "end_date": "12-2025"
  }' | jq -r '.id')

echo "Created ID: $SUB_ID"

echo "2. List subscriptions"
curl -s -f "$BASE/subscriptions?user_id=11111111-1111-1111-1111-111111111111" | jq .

echo "3. Aggregate (all services)"
curl -s -f "$BASE/subscriptions/aggregate?user_id=11111111-1111-1111-1111-111111111111&start_date=01-2025&end_date=05-2025" | jq .

echo "4. Aggregate (filtered)"
curl -s -f "$BASE/subscriptions/aggregate?user_id=11111111-1111-1111-1111-111111111111&service_name=Litres&start_date=01-2025&end_date=05-2025" | jq .

echo "DONE"