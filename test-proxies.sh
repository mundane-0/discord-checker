#!/bin/bash

INPUT="proxy.txt"
OUTPUT="proxy-fast.txt"
TIMEOUT=5
TEST_URL="https://discord.com/api/v9/unique-username/username-attempt-unauthed"

> "$OUTPUT"

while IFS= read -r line; do
    [ -z "$line" ] && continue
    proxy="http://$line"
    start=$(date +%s%N)
    code=$(curl -s -o /dev/null -w "%{http_code}" \
        --connect-timeout $TIMEOUT \
        --max-time $TIMEOUT \
        -x "$proxy" \
        "$TEST_URL" 2>/dev/null)
    end=$(date +%s%N)
    ms=$(( (end - start) / 1000000 ))
    
    if [ "$code" = "200" ] || [ "$code" = "400" ] || [ "$code" = "401" ] || [ "$code" = "429" ]; then
        echo "$ms ms | $line | HTTP $code" | tee -a "$OUTPUT"
    fi
done < "$INPUT"

echo ""
echo "=== Tris par vitesse ==="
sort -n "$OUTPUT" | head -n 30
