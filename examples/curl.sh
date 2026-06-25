#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${LYAI_BASE_URL:-https://ai-image.ailinyu.de}"
: "${LYAI_API_KEY:?set LYAI_API_KEY}"

if command -v python3 >/dev/null 2>&1; then
  PYTHON_BIN="${PYTHON_BIN:-python3}"
else
  PYTHON_BIN="${PYTHON_BIN:-python}"
fi

TASK_JSON=$(curl -fsS -X POST "$BASE_URL/v1/image-tasks" \
  -H "Authorization: Bearer $LYAI_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "provider":"image-2",
    "model":"gpt-image-2",
    "mode":"text-to-image",
    "prompt":"a cinematic portrait of a girl in neon rain",
    "ratio":"1:1",
    "resolution":"standard",
    "quality":"auto",
    "outputFormat":"png",
    "count":1,
    "concurrency":1
  }')

echo "$TASK_JSON"
TASK_ID=$(printf '%s' "$TASK_JSON" | "$PYTHON_BIN" -c "import sys,json; print(json.load(sys.stdin)['task']['id'])")

while true; do
  TASK_JSON=$(curl -fsS "$BASE_URL/v1/image-tasks/$TASK_ID" -H "Authorization: Bearer $LYAI_API_KEY")
  STATUS=$(printf '%s' "$TASK_JSON" | "$PYTHON_BIN" -c "import sys,json; print(json.load(sys.stdin)['task']['status'])")
  echo "$STATUS"
  case "$STATUS" in
    succeeded|partial_failed|failed|cancelled|interrupted) break ;;
  esac
  sleep 2
done

if [[ "$STATUS" == "succeeded" || "$STATUS" == "partial_failed" ]]; then
  printf '%s' "$TASK_JSON" | "$PYTHON_BIN" -c 'import sys,json; [print(r["index"]) for r in json.load(sys.stdin)["task"].get("results", []) if r.get("ok")]' |
  while read -r INDEX; do
    curl -fsS "$BASE_URL/v1/image-tasks/$TASK_ID/images/$INDEX" \
      -H "Authorization: Bearer $LYAI_API_KEY" \
      -o "result-$INDEX.png"
  done
fi