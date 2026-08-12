# tmux-web: Web-Based tmux Client with Session Sidebar

**Date**: 2026-08-12
**Status**: Approved

## Overview

A web-based tmux client that provides a persistent clickable sidebar showing all tmux sessions and windows, with a full terminal emulator pane. Built as a tmux plugin (TPM) using Go + vanilla JS + xterm.js.

## Requirements

- Persistent sidebar showing all tmux sessions
- Click session to switch, click window to switch
- Create, kill, rename sessions from sidebar
- Show windows per session (expand/collapse)
- Full terminal emulation in browser (xterm.js)
- Right-click context menus on sessions/windows
- Catppuccin Mocha theme matching user's tmux config
- TPM plugin installation (`set -g @plugin 'you/tmux-web'`)
- Single Go binary, no external dependencies

## Architecture

```
┌─────────────────────────────────────────────────┐
│                   Browser                        │
│  ┌──────────┐  ┌────────────────────────────┐   │
│  │ Sidebar   │  │  xterm.js terminal pane    │   │
│  │ (sessions │  │  (WebSocket to backend)    │   │
│  │  windows) │  │                            │   │
│  └──────────┘  └────────────────────────────┘   │
└───────────────────────────┬─────────────────────┘
                            │ WebSocket + REST
                            ▼
┌─────────────────────────────────────────────────┐
│              Go Backend (single binary)          │
│                                                  │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│  │ HTTP     │  │ WS Hub   │  │ tmux CLI     │  │
│  │ Server   │  │ (events) │  │ wrapper      │  │
│  └──────────┘  └──────────┘  └──────────────┘  │
│                                                  │
│  Static assets embedded via go:embed             │
└───────────────────────────┬─────────────────────┘
                            │ shell out
                            ▼
                    ┌──────────────┐
                    │  tmux server │
                    │  (existing)  │
                    └──────────────┘
```

## Frontend Design

### Layout

```
┌──────────────┬─────────────────────────────────┐
│  SIDEBAR     │  TERMINAL PANE                  │
│  250px wide  │  (xterm.js, fills remaining)    │
│              │                                 │
│  ▸ session1  │  $ echo hello                   │
│    window 0  │  hello                          │
│    window 1  │  $ _                            │
│              │                                 │
│    session2  │                                 │
│    window 0  │                                 │
│              │                                 │
│  [+ New]     │                                 │
└──────────────┴─────────────────────────────────┘
```

### Sidebar Features

- Sessions listed with expand/collapse for windows
- Active session/window highlighted (catppuccin colors)
- Click session → switch, click window → switch
- Right-click context menu: rename, kill
- `+ New` button at bottom → creates new session
- Auto-refreshes on session create/kill/rename (via WS events)

### Terminal Pane

- xterm.js with WebGL renderer
- Full color support, mouse passthrough
- Resizes with browser window (sends tmux resize on resize events)
- Attach to active tmux pane of selected session/window

### Theme: Catppuccin Mocha

| Element | Color |
|---------|-------|
| Sidebar bg | #1e1e2e (base) |
| Active item bg | #313244 (surface0) |
| Active item text | #cdd6f4 (text) |
| Inactive text | #a6adc8 (subtext0) |
| Accent | #cba6f7 (mauve) |
| Window bg | #181825 (mantle) |

## Backend API

### REST Endpoints

```
GET    /api/sessions                        → list all sessions + windows
POST   /api/sessions                        → create new session {name}
DELETE /api/sessions/:name                  → kill session
PATCH  /api/sessions/:name                  → rename session {new_name}
GET    /api/sessions/:name/windows          → list windows in session
POST   /api/sessions/:name/windows/:idx/switch → switch to window
```

### WebSocket `/ws`

**Client → Server:**
```json
{"type": "input", "data": "..."}
{"type": "resize", "cols": 80, "rows": 24}
{"type": "attach", "session": "name", "window": 0}
```

**Server → Client:**
```json
{"type": "output", "data": "..."}
{"type": "sessions", "data": [{"name": "s1", "windows": [...]}]}
{"type": "event", "action": "created"|"killed"|"renamed", "name": "..."}
```

### tmux Integration

- `tmux list-sessions -F "#{session_name}"` for session list
- `tmux list-windows -t session -F "#{window_index}:#{window_name}"` for windows
- Pane output streaming via `tmux pipe-pane` or `tmux -CC` clone mode
- Session polling every 2s for sidebar updates

## Project Structure

```
tmux-web/
├── main.go                 # entry point, HTTP server
├── go.mod
├── go.sum
├── internal/
│   ├── server/
│   │   ├── http.go         # REST handlers
│   │   ├── ws.go           # WebSocket hub + handlers
│   │   └── static.go       # go:embed static files
│   ├── tmux/
│   │   ├── client.go        # tmux CLI wrapper
│   │   ├── session.go       # session operations
│   │   └── stream.go        # pane output streaming
│   └── types/
│       └── types.go         # shared types
├── web/
│   ├── index.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       ├── app.js           # main app logic
│       ├── sidebar.js       # sidebar component
│       ├── terminal.js      # xterm.js wrapper
│       └── ws.js            # WebSocket client
├── tmux-web.tmux            # TPM plugin entry script
└── README.md
```

## TPM Plugin Integration

- `tmux-web.tmux` shell script: starts Go binary in background, opens browser
- Default port: 7890 (configurable via `@tmux-web-port`)
- Binary compiled for current OS
- Install: `set -g @plugin 'you/tmux-web'` in `.tmux.conf`

### Install Flow

1. TPM installs plugin (clones repo)
2. `tmux-web.tmux` runs, starts Go binary on port 7890
3. Browser auto-opens to `http://localhost:7890`

## Dependencies

### Go
- `github.com/gorilla/websocket` — WebSocket support
- Standard library for HTTP, JSON, os/exec

### Frontend (vendored, no npm)
- xterm.js — terminal emulator
- xterm-addon-fit — auto-resize
- xterm-addon-webgl — GPU renderer

## Error Handling

- tmux not installed → show error page with install instructions
- tmux server not running → show "no tmux sessions" message
- WebSocket disconnect → auto-reconnect with backoff
- Session killed while viewing → switch to nearest session
- Port conflict → try next port, show URL in tmux status

## Future Enhancements (Out of Scope)

- Authentication (password/htpasswd)
- Multiple pane support (split view in browser)
- Drag-and-drop window reordering
- tmux plugin integration (resurrect, continuum)
- HTTPS/TLS support
