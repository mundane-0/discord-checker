#!/bin/bash
INPUT="proxy.txt"
TIMEOUT=4
URL="https://discord.com/api/v9/unique-username/username-attempt-unauthed"

cat "$INPUT" | grep -v '^\s*$' | xargs -I {} -P 60 sh -c '
  line="$1"
  proxy="http://$line"
  start=$(date +%s%N)
  code=$(curl -s -o /dev/null -w "%{http_code}" \
      --connect-timeout '"$TIMEOUT"' \
      --max-time '"$TIMEOUT"' \
      -x "$proxy" \
      '"$URL"' 2>/dev/null)
  end=$(date +%s%N)
  ms=$(( (end - start) / 1000000 ))
  case "$code" in
    200|400|401|429) echo "$ms|$line|$code" ;;
  esac
' _ {} | sort -n -t'|' -k1
