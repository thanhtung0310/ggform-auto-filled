#!/bin/bash

# Script to help identify Google Form field IDs
# Usage: ./scripts/find_form_fields.sh <FORM_URL>

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if URL is provided
if [ -z "$1" ]; then
    echo -e "${RED}Error: No form URL provided${NC}"
    echo "Usage: $0 <GOOGLE_FORM_URL>"
    echo "Example: $0 https://docs.google.com/forms/d/YOUR_FORM_ID/viewform"
    exit 1
fi

FORM_URL="$1"

# Check if URL is a Google Form
if [[ ! "$FORM_URL" =~ ^https://docs\.google\.com/forms/ ]]; then
    echo -e "${RED}Error: URL doesn't appear to be a Google Form${NC}"
    echo "URL should start with: https://docs.google.com/forms/"
    exit 1
fi

echo -e "${GREEN}Fetching form HTML...${NC}"

# Normalize URL: remove query/fragment and force viewform endpoint.
FORM_URL="${FORM_URL%%\?*}"
FORM_URL="${FORM_URL%%\#*}"
if [[ "$FORM_URL" =~ /formResponse$ ]]; then
    FORM_URL="${FORM_URL/formResponse/viewform}"
fi
if [[ ! "$FORM_URL" =~ /viewform$ ]]; then
    if [[ "$FORM_URL" =~ /$ ]]; then
        FORM_URL="${FORM_URL}viewform"
    else
        FORM_URL="${FORM_URL}/viewform"
    fi
fi

# Fetch the form HTML
HTML=$(curl -sL "$FORM_URL" || true)

if [ -z "$HTML" ]; then
    echo -e "${RED}Error: Failed to fetch form HTML${NC}"
    echo "Please check:"
    echo "  1. The URL is correct"
    echo "  2. The form is publicly accessible"
    echo "  3. You have internet connection"
    exit 1
fi

echo -e "${GREEN}Searching for field IDs...${NC}\n"

# Extract submission URL and form ID from HTML when available.
FORM_RESPONSE_URL=$(echo "$HTML" | grep -Eo 'https://docs\.google\.com/forms/d/e/[^" ]+/formResponse' | head -1 || true)
if [ -n "$FORM_RESPONSE_URL" ]; then
    FORM_ID=$(echo "$FORM_RESPONSE_URL" | grep -Eo '/d/e/[^/]+' | cut -d/ -f4)
else
    FORM_ID=$(echo "$FORM_URL" | grep -Eo '/d/[^/]+' | cut -d/ -f3)
fi

# Primary extraction: entry.* names in plain HTML.
ENTRY_IDS=$(echo "$HTML" | grep -oE 'entry\.[0-9]+' | sort -u || true)

if [ -z "$ENTRY_IDS" ]; then
    echo -e "${YELLOW}No direct entry.* IDs found. Trying FB_PUBLIC_LOAD_DATA_ fallback...${NC}"

    # Modern Google Forms often embed item IDs inside FB_PUBLIC_LOAD_DATA_.
    # Pattern captures IDs that look like: [123456789,[[
    FALLBACK_IDS=$(echo "$HTML" | grep -Eo '\[[0-9]{6,},\[\[' | sed -E 's/^\[([0-9]+),\[\[/\1/' | sort -u || true)

    if [ -n "$FALLBACK_IDS" ]; then
        ENTRY_IDS=$(echo "$FALLBACK_IDS" | sed 's/^/entry./')
        echo -e "${GREEN}Fallback extraction succeeded.${NC}"
    else
        echo -e "${YELLOW}No field IDs found automatically.${NC}"
        echo ""
        echo "This could mean:"
        echo "  1. The form requires authentication"
        echo "  2. The form is restricted by owner settings"
        echo "  3. Google changed the page structure"
        echo ""
        echo -e "${YELLOW}Manual inspection required:${NC}"
        echo "  1. Open the form in your browser"
        echo "  2. Right-click and select 'View Page Source'"
        echo "  3. Search for 'FB_PUBLIC_LOAD_DATA_'"
        echo "  4. Find item IDs in patterns like: [123456789,[["
        exit 1
    fi
fi

# Count entries
COUNT=$(echo "$ENTRY_IDS" | wc -l | tr -d ' ')

echo -e "${GREEN}Found $COUNT form field(s):${NC}\n"

# Display entry IDs
INDEX=1
while IFS= read -r entry; do
    echo "  Field $INDEX: $entry"
    ((INDEX++))
done <<< "$ENTRY_IDS"

echo ""
echo -e "${GREEN}Next steps:${NC}"
echo "  1. Create your Excel file with these column headers:"
echo "     ${ENTRY_IDS//$'\n'/ | }"
echo ""
echo "  2. Or use custom mapping in cmd/main.go:"
echo "     fieldMapping := map[string]string{"

INDEX=1
while IFS= read -r entry; do
    echo "         \"Column$INDEX\": \"$entry\","
    ((INDEX++))
done <<< "$ENTRY_IDS"

echo "     }"
echo ""
echo "  3. Update GOOGLE_FORM_URL in config.env to use /formResponse:"
if [ -n "$FORM_RESPONSE_URL" ]; then
    echo "     GOOGLE_FORM_URL=$FORM_RESPONSE_URL"
else
    echo "     GOOGLE_FORM_URL=https://docs.google.com/forms/d/$FORM_ID/formResponse"
fi
echo ""

# Save to file
OUTPUT_FILE="form_fields.txt"
echo -e "${GREEN}Saving field IDs to $OUTPUT_FILE...${NC}"

cat > "$OUTPUT_FILE" << EOF
Google Form Field IDs
Generated: $(date)
Form URL: $FORM_URL

Field IDs found ($COUNT):
$ENTRY_IDS

Example Excel header (using entry IDs directly):
${ENTRY_IDS//$'\n'/ | }

Example field mapping (for readable column names):
fieldMapping := map[string]string{
$(INDEX=1; while IFS= read -r entry; do echo "    \"Column$INDEX\": \"$entry\","; ((INDEX++)); done <<< "$ENTRY_IDS")
}

Form submission URL:
${FORM_RESPONSE_URL:-https://docs.google.com/forms/d/$FORM_ID/formResponse}
EOF

echo -e "${GREEN}Field IDs saved to: $OUTPUT_FILE${NC}"
echo ""
echo -e "${YELLOW}Note: You may need to manually identify which field ID corresponds to which question${NC}"
echo "      by inspecting the form HTML or testing with sample submissions."
