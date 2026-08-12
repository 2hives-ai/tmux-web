#!/usr/bin/env bash
# tmux-web.tmux

CURRENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PORT=$(tmux show-option -gqv @tmux-web-port)
PORT=${PORT:-7890}

# Kill existing instance
pkill -f "tmux-web.*-port.*$PORT" 2>/dev/null || true

# Start the server
"$CURRENT_DIR/tmux-web" -port "$PORT" &

# Open browser
sleep 1
if command -v xdg-open &>/dev/null; then
    xdg-open "http://localhost:$PORT"
elif command -v open &>/dev/null; then
    open "http://localhost:$PORT"
fi

tmux display-message "tmux-web started on http://localhost:$PORT"
