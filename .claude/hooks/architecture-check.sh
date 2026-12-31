#!/usr/bin/env bash
set -u

input=""
if [[ ! -t 0 ]]; then
  input="$(cat)"
fi

extract_file_path() {
  if command -v jq >/dev/null 2>&1; then
    printf '%s' "$input" | jq -r '.tool_input.file_path // empty' 2>/dev/null || true
    return 0
  fi

  if command -v python3 >/dev/null 2>&1; then
    printf '%s' "$input" | python3 -c '
import json, sys
try:
    data = json.load(sys.stdin)
    path = data.get("tool_input", {}).get("file_path", "")
    if isinstance(path, str):
        print(path)
except Exception:
    pass
' 2>/dev/null || true
    return 0
  fi

  printf '%s' "$input" \
    | tr '\n' ' ' \
    | grep -o '"file_path"[[:space:]]*:[[:space:]]*"[^"]*"' \
    | head -n 1 \
    | sed -E 's/^.*"file_path"[[:space:]]*:[[:space:]]*"([^"]*)"$/\1/' \
    || true
}

file_path="$(extract_file_path)"
if [[ -n "$file_path" ]]; then
  case "$file_path" in
    *.go) ;;
    *) exit 0 ;;
  esac
elif [[ -n "$input" ]]; then
  printf '%s\n' 'architecture-check: unable to parse hook input; skipping architecture check' >&2
  exit 0
fi

root="${CLAUDE_PROJECT_DIR:-}"
if [[ -z "$root" ]]; then
  root="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
fi
if [[ -z "$root" ]] || [[ ! -d "$root" ]]; then
  exit 0
fi
cd "$root" || exit 0

if output="$(go run github.com/fe3dback/go-arch-lint@v1.19.3 check 2>&1)"; then
  exit 0
fi

printf '%s\n' "$output" >&2
exit 2
