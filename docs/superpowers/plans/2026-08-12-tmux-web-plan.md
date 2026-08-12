# tmux-web Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a web-based tmux client with a clickable session sidebar and full terminal emulation, packaged as a TPM plugin.

**Architecture:** Go backend serves HTTP + WebSocket, embeds static files via go:embed. Uses tmux CLI commands for session management and streams pane output to xterm.js in the browser.

**Tech Stack:** Go (backend), vanilla JS + xterm.js (frontend), gorilla/websocket (WebSocket), go:embed (static assets)

## Global Constraints

- Go 1.21+ required for go:embed support
- tmux 3.0+ required for `-JC` flag support
- No npm/node — xterm.js vendored as static files
- All static assets embedded in Go binary via go:embed
- Catppuccin Mocha theme colors throughout
- Default port 7890, configurable via `@tmux-web-port` tmux option

---

### Task 1: Go Project Scaffolding

**Files:**
- Create: `tmux-web/go.mod`
- Create: `tmux-web/main.go`
- Create: `tmux-web/internal/types/types.go`

**Interfaces:**
- Produces: Go module `tmux-web`, main entry point, shared types

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/gbacs/tmux-web
go mod init tmux-web
```

- [ ] **Step 2: Create shared types**

```go
// internal/types/types.go
package types

type Session struct {
	Name    string   `json:"name"`
	Windows []Window `json:"windows"`
}

type Window struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
}

type WSMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data,omitempty"`
	Session string      `json:"session,omitempty"`
	Window  int         `json:"window,omitempty"`
	Cols    int         `json:"cols,omitempty"`
	Rows    int         `json:"rows,omitempty"`
}
```

- [ ] **Step 3: Create minimal main.go**

```go
// main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := "7890"
	if p := os.Getenv("TMUX_WEB_PORT"); p != "" {
		port = p
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "tmux-web placeholder")
	})

	log.Printf("tmux-web listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
```

- [ ] **Step 4: Verify it builds and runs**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
./tmux-web &
curl http://localhost:7890
# Expected: "tmux-web placeholder"
kill %1
```

- [ ] **Step 5: Commit**

```bash
git init
git add .
git commit -m "feat: scaffold Go project with types and placeholder server"
```

---

### Task 2: tmux CLI Wrapper

**Files:**
- Create: `tmux-web/internal/tmux/client.go`
- Create: `tmux-web/internal/tmux/client_test.go`

**Interfaces:**
- Produces: `tmux.Client` with methods `ListSessions()`, `ListWindows()`, `KillSession()`, `RenameSession()`, `NewSession()`

- [ ] **Step 1: Write failing test for ListSessions**

```go
// internal/tmux/client_test.go
package tmux

import (
	"testing"
)

func TestListSessions(t *testing.T) {
	c := NewClient()
	sessions, err := c.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	// Should return at least empty slice, not nil
	if sessions == nil {
		t.Fatal("ListSessions returned nil")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /home/gbacs/tmux-web
go test ./internal/tmux/ -v -run TestListSessions
# Expected: FAIL - NewClient not defined
```

- [ ] **Step 3: Implement tmux client**

```go
// internal/tmux/client.go
package tmux

import (
	"fmt"
	"os/exec"
	"strings"
	"tmux-web/internal/types"
)

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) ListSessions() ([]types.Session, error) {
	out, err := exec.Command("tmux", "list-sessions", "-F", "#{session_name}").Output()
	if err != nil {
		return []types.Session{}, nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	sessions := make([]types.Session, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		windows, _ := c.ListWindows(line)
		sessions = append(sessions, types.Session{
			Name:    line,
			Windows: windows,
		})
	}
	return sessions, nil
}

func (c *Client) ListWindows(session string) ([]types.Window, error) {
	out, err := exec.Command("tmux", "list-windows", "-t", session, "-F", "#{window_index}:#{window_name}").Output()
	if err != nil {
		return []types.Window{}, nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	windows := make([]types.Window, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		var idx int
		fmt.Sscanf(parts[0], "%d", &idx)
		windows = append(windows, types.Window{
			Index: idx,
			Name:  parts[1],
		})
	}
	return windows, nil
}

func (c *Client) NewSession(name string) error {
	return exec.Command("tmux", "new-session", "-d", "-s", name).Run()
}

func (c *Client) KillSession(name string) error {
	return exec.Command("tmux", "kill-session", "-t", name).Run()
}

func (c *Client) RenameSession(old, new string) error {
	return exec.Command("tmux", "rename-session", "-t", old, new).Run()
}

func (c *Client) SwitchSession(session string) error {
	return exec.Command("tmux", "switch-client", "-t", session).Run()
}

func (c *Client) SwitchWindow(session string, index int) error {
	target := fmt.Sprintf("%s:%d", session, index)
	return exec.Command("tmux", "select-window", "-t", target).Run()
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
cd /home/gbacs/tmux-web
go test ./internal/tmux/ -v -run TestListSessions
# Expected: PASS
```

- [ ] **Step 5: Commit**

```bash
git add internal/tmux/
git commit -m "feat: add tmux CLI wrapper for session management"
```

---

### Task 3: WebSocket Hub

**Files:**
- Create: `tmux-web/internal/server/ws.go`

**Interfaces:**
- Produces: `Hub` struct with `Run()`, `Broadcast()`, `Register/Unregister` channels

- [ ] **Step 1: Implement WebSocket hub**

```go
// internal/server/ws.go
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"tmux-web/internal/types"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Broadcast(msg types.WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}
	h.broadcast <- data
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		var msg types.WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}
		// Handle input messages (forwarded to tmux)
		if msg.Type == "input" {
			// Will be handled by terminal streaming task
		}
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()
	for message := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}

func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256)}
	hub.register <- client
	go client.writePump()
	go client.readPump()
}
```

- [ ] **Step 2: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go get github.com/gorilla/websocket
go build ./...
# Expected: success
```

- [ ] **Step 3: Commit**

```bash
go mod tidy
git add .
git commit -m "feat: add WebSocket hub for real-time communication"
```

---

### Task 4: REST API Handlers

**Files:**
- Create: `tmux-web/internal/server/http.go`

**Interfaces:**
- Produces: HTTP handlers for `/api/sessions` CRUD

- [ ] **Step 1: Implement REST handlers**

```go
// internal/server/http.go
package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"tmux-web/internal/tmux"
)

type HTTPServer struct {
	tmux *tmux.Client
	hub  *Hub
}

func NewHTTPServer(tmuxClient *tmux.Client, hub *Hub) *HTTPServer {
	return &HTTPServer{tmux: tmuxClient, hub: hub}
}

func (s *HTTPServer) HandleSessions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		sessions, err := s.tmux.ListSessions()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(sessions)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if req.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		if err := s.tmux.NewSession(req.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "created", Session: req.Name})
		w.WriteHeader(http.StatusCreated)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) HandleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	name = strings.Split(name, "/")[0]

	switch r.Method {
	case http.MethodDelete:
		if err := s.tmux.KillSession(name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "killed", Session: name})
		w.WriteHeader(http.StatusOK)

	case http.MethodPatch:
		var req struct {
			NewName string `json:"new_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if err := s.tmux.RenameSession(name, req.NewName); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.hub.Broadcast(types.WSMessage{Type: "event", Action: "renamed", Session: req.NewName})
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/sessions", s.HandleSessions)
	mux.HandleFunc("/api/sessions/", s.HandleSession)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		HandleWebSocket(s.hub, w, r)
	})
}
```

- [ ] **Step 2: Update main.go to use HTTP server**

```go
// main.go
package main

import (
	"log"
	"net/http"
	"os"
	"tmux-web/internal/server"
	"tmux-web/internal/tmux"
)

func main() {
	port := "7890"
	if p := os.Getenv("TMUX_WEB_PORT"); p != "" {
		port = p
	}

	tmuxClient := tmux.NewClient()
	hub := server.NewHub()
	go hub.Run()

	httpServer := server.NewHTTPServer(tmuxClient, hub)

	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)

	log.Printf("tmux-web listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

- [ ] **Step 3: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
# Expected: success
```

- [ ] **Step 4: Commit**

```bash
git add .
git commit -m "feat: add REST API handlers for session CRUD"
```

---

### Task 5: Frontend HTML + CSS (Static Assets)

**Files:**
- Create: `tmux-web/web/index.html`
- Create: `tmux-web/web/css/style.css`
- Create: `tmux-web/internal/server/static.go`

**Interfaces:**
- Produces: Embedded static files, HTML layout with sidebar + terminal

- [ ] **Step 1: Create HTML layout**

```html
<!-- web/index.html -->
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>tmux-web</title>
    <link rel="stylesheet" href="/css/style.css">
    <link rel="stylesheet" href="/xterm/xterm.css">
</head>
<body>
    <div id="app">
        <aside id="sidebar">
            <div id="sidebar-header">
                <h2>Sessions</h2>
                <button id="btn-new-session" title="New Session">+</button>
            </div>
            <div id="session-list"></div>
        </aside>
        <main id="terminal-container">
            <div id="terminal"></div>
        </main>
    </div>
    <div id="context-menu" class="hidden">
        <div class="context-item" data-action="rename">Rename</div>
        <div class="context-item" data-action="kill">Kill</div>
    </div>
    <div id="new-session-dialog" class="hidden">
        <div class="dialog-content">
            <h3>New Session</h3>
            <input type="text" id="new-session-name" placeholder="Session name">
            <div class="dialog-buttons">
                <button id="btn-cancel">Cancel</button>
                <button id="btn-create">Create</button>
            </div>
        </div>
    </div>
    <script src="/xterm/xterm.js"></script>
    <script src="/xterm/addon-fit.js"></script>
    <script src="/xterm/addon-webgl.js"></script>
    <script src="/js/app.js"></script>
</body>
</html>
```

- [ ] **Step 2: Create CSS with Catppuccin Mocha theme**

```css
/* web/css/style.css */
:root {
    --ctp-base: #1e1e2e;
    --ctp-mantle: #181825;
    --ctp-crust: #11111b;
    --ctp-surface0: #313244;
    --ctp-surface1: #45475a;
    --ctp-text: #cdd6f4;
    --ctp-subtext0: #a6adc8;
    --ctp-mauve: #cba6f7;
    --ctp-red: #f38ba8;
    --ctp-green: #a6e3a1;
    --ctp-yellow: #f9e2af;
}

* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: 'Segoe UI', system-ui, sans-serif;
    background: var(--ctp-base);
    color: var(--ctp-text);
    height: 100vh;
    overflow: hidden;
}

#app {
    display: flex;
    height: 100vh;
}

#sidebar {
    width: 250px;
    background: var(--ctp-mantle);
    border-right: 1px solid var(--ctp-surface0);
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
}

#sidebar-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--ctp-surface0);
}

#sidebar-header h2 {
    font-size: 14px;
    font-weight: 600;
    color: var(--ctp-subtext0);
    text-transform: uppercase;
    letter-spacing: 1px;
}

#btn-new-session {
    background: var(--ctp-mauve);
    color: var(--ctp-crust);
    border: none;
    width: 28px;
    height: 28px;
    border-radius: 6px;
    cursor: pointer;
    font-size: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
}

#btn-new-session:hover {
    opacity: 0.9;
}

#session-list {
    flex: 1;
    overflow-y: auto;
    padding: 8px 0;
}

.session-item {
    padding: 8px 16px;
    cursor: pointer;
    border-radius: 6px;
    margin: 2px 8px;
}

.session-item:hover {
    background: var(--ctp-surface0);
}

.session-item.active {
    background: var(--ctp-surface0);
    border-left: 3px solid var(--ctp-mauve);
}

.session-name {
    font-weight: 600;
    font-size: 14px;
}

.window-item {
    padding: 6px 16px 6px 32px;
    cursor: pointer;
    font-size: 13px;
    color: var(--ctp-subtext0);
    margin: 1px 8px;
    border-radius: 4px;
}

.window-item:hover {
    background: var(--ctp-surface0);
}

.window-item.active {
    color: var(--ctp-text);
    background: var(--ctp-surface0);
}

#terminal-container {
    flex: 1;
    padding: 8px;
    background: var(--ctp-base);
}

#terminal {
    height: 100%;
}

/* Context menu */
#context-menu {
    position: fixed;
    background: var(--ctp-surface0);
    border: 1px solid var(--ctp-surface1);
    border-radius: 8px;
    padding: 4px 0;
    min-width: 160px;
    z-index: 1000;
    box-shadow: 0 4px 12px rgba(0,0,0,0.3);
}

.context-item {
    padding: 8px 16px;
    cursor: pointer;
    font-size: 13px;
}

.context-item:hover {
    background: var(--ctp-surface1);
}

/* Dialog */
#new-session-dialog {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0,0,0,0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1001;
}

.dialog-content {
    background: var(--ctp-mantle);
    border: 1px solid var(--ctp-surface0);
    border-radius: 12px;
    padding: 24px;
    min-width: 300px;
}

.dialog-content h3 {
    margin-bottom: 16px;
}

.dialog-content input {
    width: 100%;
    padding: 8px 12px;
    background: var(--ctp-surface0);
    border: 1px solid var(--ctp-surface1);
    border-radius: 6px;
    color: var(--ctp-text);
    font-size: 14px;
    margin-bottom: 16px;
}

.dialog-buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
}

.dialog-buttons button {
    padding: 8px 16px;
    border-radius: 6px;
    border: none;
    cursor: pointer;
    font-size: 14px;
}

#btn-cancel {
    background: var(--ctp-surface0);
    color: var(--ctp-text);
}

#btn-create {
    background: var(--ctp-mauve);
    color: var(--ctp-crust);
}

.hidden {
    display: none !important;
}
```

- [ ] **Step 3: Create static file embedder**

```go
// internal/server/static.go
package server

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web/*
var webFS embed.FS

func StaticHandler() http.Handler {
	fsys, _ := fs.Sub(webFS, "web")
	return http.FileServer(fsys)
}
```

- [ ] **Step 4: Update main.go to serve static files**

```go
// main.go - add to RegisterRoutes or main
mux.Handle("/", server.StaticHandler())
```

- [ ] **Step 5: Verify it builds and serves**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
./tmux-web &
curl http://localhost:7890/
# Expected: HTML content
kill %1
```

- [ ] **Step 6: Commit**

```bash
git add web/ internal/server/static.go
git commit -m "feat: add frontend HTML/CSS with Catppuccin Mocha theme"
```

---

### Task 6: Frontend JavaScript - Sidebar

**Files:**
- Create: `tmux-web/web/js/app.js`

**Interfaces:**
- Produces: Sidebar rendering, session list updates, click handlers

- [ ] **Step 1: Create main app.js with sidebar logic**

```javascript
// web/js/app.js
class TmuxWeb {
    constructor() {
        this.ws = null;
        this.sessions = [];
        this.activeSession = null;
        this.activeWindow = null;
        this.init();
    }

    init() {
        this.connectWS();
        this.fetchSessions();
        this.setupEventListeners();
    }

    connectWS() {
        const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
        this.ws = new WebSocket(`${protocol}//${location.host}/ws`);

        this.ws.onmessage = (event) => {
            const msg = JSON.parse(event.data);
            if (msg.type === 'sessions') {
                this.sessions = msg.data;
                this.renderSidebar();
            } else if (msg.type === 'event') {
                this.fetchSessions();
            }
        };

        this.ws.onclose = () => {
            setTimeout(() => this.connectWS(), 1000);
        };
    }

    async fetchSessions() {
        const res = await fetch('/api/sessions');
        this.sessions = await res.json();
        this.renderSidebar();
    }

    renderSidebar() {
        const list = document.getElementById('session-list');
        list.innerHTML = '';

        this.sessions.forEach(session => {
            const sessionEl = document.createElement('div');
            sessionEl.className = `session-item${session.name === this.activeSession ? ' active' : ''}`;
            sessionEl.innerHTML = `<div class="session-name">${this.escapeHtml(session.name)}</div>`;
            sessionEl.onclick = () => this.switchSession(session.name);
            sessionEl.oncontextmenu = (e) => this.showContextMenu(e, 'session', session.name);
            list.appendChild(sessionEl);

            session.windows.forEach(window => {
                const windowEl = document.createElement('div');
                windowEl.className = `window-item${session.name === this.activeSession && window.index === this.activeWindow ? ' active' : ''}`;
                windowEl.textContent = `${window.index}: ${window.name}`;
                windowEl.onclick = () => this.switchWindow(session.name, window.index);
                windowEl.oncontextmenu = (e) => this.showContextMenu(e, 'window', session.name, window.index);
                list.appendChild(windowEl);
            });
        });
    }

    async switchSession(name) {
        this.activeSession = name;
        this.activeWindow = null;
        this.renderSidebar();
        // Attach terminal to session
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'attach',
                session: name,
                window: 0
            }));
        }
    }

    async switchWindow(session, index) {
        this.activeSession = session;
        this.activeWindow = index;
        this.renderSidebar();
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'attach',
                session: session,
                window: index
            }));
        }
    }

    showContextMenu(e, type, name, windowIndex) {
        e.preventDefault();
        const menu = document.getElementById('context-menu');
        menu.classList.remove('hidden');
        menu.style.left = e.clientX + 'px';
        menu.style.top = e.clientY + 'px';
        menu.dataset.type = type;
        menu.dataset.name = name;
        menu.dataset.window = windowIndex || '';
    }

    hideContextMenu() {
        document.getElementById('context-menu').classList.add('hidden');
    }

    setupEventListeners() {
        // Hide context menu on click
        document.addEventListener('click', () => this.hideContextMenu());

        // Context menu actions
        document.querySelectorAll('.context-item').forEach(item => {
            item.onclick = async (e) => {
                const menu = document.getElementById('context-menu');
                const action = item.dataset.action;
                const type = menu.dataset.type;
                const name = menu.dataset.name;

                if (action === 'kill' && type === 'session') {
                    await fetch(`/api/sessions/${name}`, { method: 'DELETE' });
                } else if (action === 'rename' && type === 'session') {
                    const newName = prompt('New name:', name);
                    if (newName && newName !== name) {
                        await fetch(`/api/sessions/${name}`, {
                            method: 'PATCH',
                            headers: { 'Content-Type': 'application/json' },
                            body: JSON.stringify({ new_name: newName })
                        });
                    }
                }
                this.hideContextMenu();
            };
        });

        // New session button
        document.getElementById('btn-new-session').onclick = () => {
            document.getElementById('new-session-dialog').classList.remove('hidden');
            document.getElementById('new-session-name').focus();
        };

        // Dialog buttons
        document.getElementById('btn-cancel').onclick = () => {
            document.getElementById('new-session-dialog').classList.add('hidden');
        };

        document.getElementById('btn-create').onclick = async () => {
            const name = document.getElementById('new-session-name').value.trim();
            if (name) {
                await fetch('/api/sessions', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name })
                });
                document.getElementById('new-session-name').value = '';
                document.getElementById('new-session-dialog').classList.add('hidden');
            }
        };

        // Enter key in dialog
        document.getElementById('new-session-name').onkeydown = (e) => {
            if (e.key === 'Enter') document.getElementById('btn-create').click();
            if (e.key === 'Escape') document.getElementById('btn-cancel').click();
        };
    }

    escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }
}

// Initialize
window.addEventListener('DOMContentLoaded', () => new TmuxWeb());
```

- [ ] **Step 2: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
# Expected: success
```

- [ ] **Step 3: Commit**

```bash
git add web/js/
git commit -m "feat: add sidebar JavaScript with session management"
```

---

### Task 7: Terminal Streaming (xterm.js)

**Files:**
- Modify: `tmux-web/internal/tmux/stream.go`
- Modify: `tmux-web/internal/server/ws.go`

**Interfaces:**
- Produces: `StreamPane()` function, WebSocket input/output handling

- [ ] **Step 1: Implement tmux pane streaming**

```go
// internal/tmux/stream.go
package tmux

import (
	"io"
	"log"
	"os/exec"
)

type PaneStream struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
}

func NewPaneStream(session string, window int) (*PaneStream, error) {
	target := session
	if window > 0 {
		target = session + ":" + string(rune('0'+window))
	}

	cmd := exec.Command("tmux", "-CC", "attach", "-t", target)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return &PaneStream{
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
	}, nil
}

func (ps *PaneStream) Read(buf []byte) (int, error) {
	return ps.stdout.Read(buf)
}

func (ps *PaneStream) Write(data []byte) (int, error) {
	return ps.stdin.Write(data)
}

func (ps *PaneStream) Close() error {
	ps.stdin.Close()
	return ps.cmd.Process.Kill()
}
```

- [ ] **Step 2: Update WebSocket handler for terminal I/O**

```go
// Add to internal/server/ws.go - update readPump

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	var stream *tmux.PaneStream

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if stream != nil {
				stream.Close()
			}
			break
		}

		var msg types.WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "attach":
			if stream != nil {
				stream.Close()
			}
			stream, err = tmux.NewPaneStream(msg.Session, msg.Window)
			if err != nil {
				log.Printf("stream error: %v", err)
				continue
			}
			go c.streamOutput(stream)

		case "input":
			if stream != nil {
				stream.Write([]byte(msg.Data))
			}

		case "resize":
			// Send resize to tmux
			cmd := exec.Command("tmux", "resize-window", "-t", msg.Session, 
				"-x", string(rune('0'+msg.Cols)), 
				"-y", string(rune('0'+msg.Rows)))
			cmd.Run()
		}
	}
}

func (c *Client) streamOutput(stream *tmux.PaneStream) {
	buf := make([]byte, 4096)
	for {
		n, err := stream.Read(buf)
		if err != nil {
			break
		}
		msg := types.WSMessage{Type: "output", Data: string(buf[:n])}
		data, _ := json.Marshal(msg)
		c.send <- data
	}
}
```

- [ ] **Step 3: Update main.go to import tmux package**

```go
import _ "tmux-web/internal/tmux"
```

- [ ] **Step 4: Add terminal initialization to frontend**

```javascript
// Add to web/js/app.js - in TmuxWeb class

initTerminal() {
    this.term = new Terminal({
        theme: {
            background: '#1e1e2e',
            foreground: '#cdd6f4',
            cursor: '#f5e0dc',
            selectionBackground: '#45475a',
        },
        fontSize: 14,
        fontFamily: 'Menlo, Monaco, "Courier New", monospace',
    });

    const fitAddon = new FitAddon.FitAddon();
    this.term.loadAddon(fitAddon);
    
    const webgl = new WebglAddon.WebglAddon();
    this.term.loadAddon(webgl);

    this.term.open(document.getElementById('terminal'));
    fitAddon.fit();

    this.term.onData(data => {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({ type: 'input', data }));
        }
    });

    window.addEventListener('resize', () => fitAddon.fit());
}

// Update connectWS to handle terminal output
connectWS() {
    // ... existing code ...
    
    this.ws.onopen = () => {
        this.initTerminal();
    };

    this.ws.onmessage = (event) => {
        const msg = JSON.parse(event.data);
        if (msg.type === 'output' && this.term) {
            this.term.write(msg.data);
        }
        // ... existing handlers ...
    };
}
```

- [ ] **Step 5: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
# Expected: success
```

- [ ] **Step 6: Commit**

```bash
git add .
git commit -m "feat: add terminal streaming with xterm.js integration"
```

---

### Task 8: Vendor xterm.js Files

**Files:**
- Create: `tmux-web/web/xterm/xterm.css`
- Create: `tmux-web/web/xterm/xterm.js`
- Create: `tmux-web/web/xterm/addon-fit.js`
- Create: `tmux-web/web/xterm/addon-webgl.js`

**Interfaces:**
- Produces: Vendored xterm.js files served as static assets

- [ ] **Step 1: Download xterm.js files**

```bash
mkdir -p /home/gbacs/tmux-web/web/xterm
cd /home/gbacs/tmux-web/web/xterm

# Download xterm 5.3.0
curl -LO https://cdn.jsdelivr.net/npm/@xterm/xterm@5.3.0/css/xterm.css
curl -LO https://cdn.jsdelivr.net/npm/@xterm/xterm@5.3.0/lib/xterm.js
curl -LO https://cdn.jsdelivr.net/npm/@xterm/addon-fit@0.8.0/lib/addon-fit.js
curl -LO https://cdn.jsdelivr.net/npm/@xterm/addon-webgl@0.15.0/lib/addon-webgl.js
```

- [ ] **Step 2: Update HTML to use vendored files**

```html
<!-- Update script/link tags in index.html -->
<link rel="stylesheet" href="/xterm/xterm.css">
<script src="/xterm/xterm.js"></script>
<script src="/xterm/addon-fit.js"></script>
<script src="/xterm/addon-webgl.js"></script>
```

- [ ] **Step 3: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
# Expected: success
```

- [ ] **Step 4: Commit**

```bash
git add web/xterm/
git commit -m "feat: vendor xterm.js static files"
```

---

### Task 9: TPM Plugin Script

**Files:**
- Create: `tmux-web/tmux-web.tmux`

**Interfaces:**
- Produces: Shell script that starts Go binary and opens browser

- [ ] **Step 1: Create TPM plugin script**

```bash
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
```

- [ ] **Step 2: Make it executable**

```bash
chmod +x /home/gbacs/tmux-web/tmux-web.tmux
```

- [ ] **Step 3: Update main.go to accept -port flag**

```go
// main.go - update to use flag package
import "flag"

func main() {
    port := flag.String("port", "7890", "Port to listen on")
    flag.Parse()
    
    // Use *port instead of hardcoded "7890"
}
```

- [ ] **Step 4: Verify it builds**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
# Expected: success
```

- [ ] **Step 5: Commit**

```bash
git add tmux-web.tmux main.go
git commit -m "feat: add TPM plugin script with browser launch"
```

---

### Task 10: README and Documentation

**Files:**
- Create: `tmux-web/README.md`

**Interfaces:**
- Produces: User-facing documentation

- [ ] **Step 1: Create README**

```markdown
# tmux-web

A web-based tmux client with a clickable session sidebar and full terminal emulation.

## Features

- Persistent sidebar showing all tmux sessions and windows
- Click to switch sessions/windows
- Create, kill, rename sessions from the browser
- Full terminal emulation (xterm.js)
- Catppuccin Mocha theme
- Single binary, no dependencies

## Installation

### TPM (Recommended)

Add to your `~/.tmux.conf`:

```bash
set -g @plugin 'yourusername/tmux-web'
```

Then press `prefix + I` to install.

### Manual

```bash
go build -o tmux-web .
./tmux-web
```

Open http://localhost:7890 in your browser.

## Configuration

| Option | Default | Description |
|--------|---------|-------------|
| `@tmux-web-port` | `7890` | Port to listen on |

## Development

```bash
go build -o tmux-web .
./tmux-web
```

## License

MIT
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add README with installation and usage"
```

---

### Task 11: Final Integration Test

- [ ] **Step 1: Build the binary**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
```

- [ ] **Step 2: Start tmux with test sessions**

```bash
tmux new-session -d -s test1
tmux new-session -d -s test2
tmux new-window -t test1 -n editor
tmux new-window -t test1 -n terminal
```

- [ ] **Step 3: Start tmux-web**

```bash
./tmux-web &
sleep 2
```

- [ ] **Step 4: Test API endpoints**

```bash
# List sessions
curl http://localhost:7890/api/sessions
# Expected: JSON with test1, test2

# Create session
curl -X POST http://localhost:7890/api/sessions -d '{"name":"test3"}'
# Expected: 201

# Kill session
curl -X DELETE http://localhost:7890/api/sessions/test3
# Expected: 200
```

- [ ] **Step 5: Open browser and verify**

```
http://localhost:7890
```

- [ ] **Step 6: Final commit**

```bash
git add .
git commit -m "chore: final integration test and cleanup"
```
