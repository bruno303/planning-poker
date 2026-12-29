#!/usr/bin/env bash
set -u

input=""
if [ ! -t 0 ]; then
  input="$(cat)"
fi

if command -v jq >/dev/null 2>&1; then
  file_path="$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty' 2>/dev/null || true)"
  if [ -n "$file_path" ] && [ "${file_path##*.}" != "go" ]; then
    exit 0
  fi
fi

root="${CLAUDE_PROJECT_DIR:-}"
if [ -z "$root" ]; then
  root="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
fi
if [ -z "$root" ] || [ ! -d "$root" ]; then
  exit 0
fi
cd "$root" || exit 0

if output="$(go run github.com/fe3dback/go-arch-lint@v1.19.3 check 2>&1)"; then
  exit 0
fi

printf '%s\n' "$output" >&2
exit 2
