#!/usr/bin/env bash
# Start the Vite dev server and watched Go API in separate tmux panes.
set -euo pipefail

project_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
session_name="stitch-dev"

if ! command -v tmux >/dev/null; then
  echo "tmux is required to run the development environment." >&2
  exit 1
fi

attach_session() {
  if [[ -n "${TMUX:-}" ]]; then
    tmux switch-client -t "$session_name"
  else
    exec tmux attach-session -t "$session_name"
  fi
}

if tmux has-session -t "$session_name" 2>/dev/null; then
  attach_session
  exit 0
fi

tmux new-session -d -s "$session_name" -n "$session_name" -c "$project_root/frontend" "npm run dev"
tmux split-window -t "$session_name" -c "$project_root/backend" "go run github.com/air-verse/air@v1.63.0 -c .air.toml"
tmux select-window -t "$session_name"
tmux attach -t "$session_name"

attach_session
