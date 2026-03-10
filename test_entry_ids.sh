#!/bin/bash

# Test script to identify correct entry IDs
# The form shows only gender question has real data, so we test entry IDs to find the working ones

FORM_URL="https://docs.google.com/forms/d/e/1FAIpQLScABH1RxZjxHlKXjXv36Oyfn9_WpiSdjgOmR0YawyAx6VEWVA/formResponse"

# List of extracted entry IDs from our fallback method
# These are in order as extracted
declare -a ENTRY_IDS=(
  "1022136228"
  "1033156833"
  "1039612946"
  "1060366387"
  "1167221222"
  "1181723821"
  "121786155"
  "1282231034"
  "1385534256"
  "1468409691"
  "1512403298"
  "1713916328"
  "1744239355"
  "1760914005"
  "1764667930"
  "1766605470"
  "1774928843"
  "1882651046"
  "188297606"
  "200581765"
  "2064388405"  # This one captured "Nữ" data, so it might be gender
  "2044259845"
  "243199697"
  "303971501"
  "320258162"
  "389073261"
  "420274586"
  "434644365"
  "52120709"
  "54217183"
  "620731924"
  "712688180"
  "797386850"
  "814944144"
  "826201403"
  "967965908"
  "972756357"
  "991106162"
)

echo "Testing entry IDs to identify which ones work..."
echo "Submitting test with each entry ID..."
echo ""

# Test 1: Just gender field with "Female" response
echo "Test 1: Submitting only gender field (2064388405) with value 'Nữ'"
curl -s -X POST "$FORM_URL" \
  -d "entry.2064388405=Nữ" \
  -w "\nStatus: %{http_code}\n" \
  -o /dev/null

sleep 1

# Test 2: Try with numeric value for gender
echo ""
echo "Test 2: Submitting gender field with numeric value (1 for Female)"
curl -s -X POST "$FORM_URL" \
  -d "entry.2064388405=1" \
  -w "\nStatus: %{http_code}\n" \
  -o /dev/null

sleep 1

# Test 3: Test first few in sequence
echo ""
echo "Test 3: Submitting first 5 entry IDs with test values"
curl -s -X POST "$FORM_URL" \
  -d "entry.1022136228=Nam" \
  -d "entry.1033156833=1" \
  -d "entry.1039612946=2" \
  -d "entry.1060366387=1" \
  -d "entry.1167221222=4" \
  -w "\nStatus: %{http_code}\n" \
  -o /dev/null

echo ""
echo "Check your Google Form responses to see which fields captured data."
echo "Note which tests succeeded and we can identify the correct entry IDs."
