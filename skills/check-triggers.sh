#!/bin/bash

# use this script to check if a skill is triggered by a set of queries defined in
# a JSON file.

QUERIES_FILE="${1:?Usage: $0 <queries.json>}"
SKILL_NAME="hvperf"
RUNS=3

# This example uses Claude Code's JSON output to check for Skill tool calls.
# Replace this function with detection logic for your agent client.
# Should return 0 (success) if the skill was invoked, 1 otherwise.
check_triggered() {
  local query="$1"
  claude -p "do you know how to benchmark a harvester cluster" \
    --output-format stream-json \
    --verbose \
    --disallowedTools "Bash Edit Write" 2>/dev/null |
    jq --unbuffered -rc --arg s "${SKILL_NAME}" \
      'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") \
        | if (.name == "Skill" and (.input.skill // "" | contains($s))) then "HIT" else "MISS" end' |
    head -n1 | grep -q "HIT"
}

count=$(jq length "$QUERIES_FILE")
for i in $(seq 0 $((count - 1))); do
  query=$(jq -r ".[$i].query" "$QUERIES_FILE")
  should_trigger=$(jq -r ".[$i].should_trigger" "$QUERIES_FILE")
  triggers=0

  for run in $(seq 1 $RUNS); do
    check_triggered "$query" && triggers=$((triggers + 1))
  done

  jq -n \
    --arg query "$query" \
    --argjson should_trigger "$should_trigger" \
    --argjson triggers "$triggers" \
    --argjson runs "$RUNS" \
    '{query: $query, should_trigger: $should_trigger, triggers: $triggers, runs: $runs, trigger_rate: ($triggers / $runs)}'
done | jq -s '.'
