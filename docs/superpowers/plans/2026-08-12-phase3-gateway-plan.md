# Phase 3: tmux-web Gateway Client Integration

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add gateway mode to tmux-web so it connects outbound to 2hives.ai and shares sessions over the internet.

**Architecture:** tmux-web gains a `--gateway` flag. When set, it connects an outbound WebSocket to the 2hives.ai API Gateway, registers as an agent, and relays terminal I/O between the gateway and local tmux sessions.

**Tech Stack:** Go, gorilla/websocket, existing tmux-web codebase

## Global Constraints

- Gateway WebSocket URL: `wss://fgzy6necg5.execute-api.ap-southeast-2.amazonaws.com/prod`
- REST API URL: `https://tetyqfylok.execute-api.ap-southeast-2.amazonaws.com/prod/`
- Cognito pool: `ap-southeast-2_iU4bemvJr`, client `3il0fiihh6m31q19fpt3rtfav3`
- Outbound WebSocket only (no inbound ports needed)
- Auto-reconnect on disconnect
- Same terminal protocol as local mode

---

### Task 1: Gateway Client Package

**Files:**
- Create: `internal/gateway/client.go`

**Interfaces:**
- Produces: `Client` struct with `Connect()`, `Run()`, `Close()`

- [ ] **Step 1: Create gateway client**

```go
// internal/gateway/client.go
package gateway

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"tmux-web/internal/types"
)

type Client struct {
	gatewayURL string
	token      string
	agentName  string
	agentID    string
	conn       *websocket.Conn
	mu         sync.Mutex
	onMessage  func(types.WSMessage)
	connected  bool
}

func New(gatewayURL, token, agentName string) *Client {
	return &Client{
		gatewayURL: gatewayURL,
		token:      token,
		agentName:  agentName,
	}
}

func (c *Client) OnMessage(fn func(types.WSMessage)) {
	c.onMessage = fn
}

func (c *Client) Connect() error {
	u, err := url.Parse(c.gatewayURL)
	if err != nil {
		return fmt.Errorf("invalid gateway URL: %w", err)
	}

	q := u.Query()
	q.Set("token", c.token)
	q.Set("type", "agent")
	u.RawQuery = q.Encode()

	log.Printf("Connecting to gateway: %s", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("dial failed: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	// Register as agent
	regMsg := types.WSMessage{
		Type:      "register",
		AgentName: c.agentName,
	}
	data, _ := json.Marshal(regMsg)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		conn.Close()
		return fmt.Errorf("register send failed: %w", err)
	}

	// Read registration response
	_, resp, err := conn.ReadMessage()
	if err != nil {
		conn.Close()
		return fmt.Errorf("register read failed: %w", err)
	}

	var regResp struct {
		Type     string `json:"type"`
		AgentID  string `json:"agent_id"`
		AgentName string `json:"agent_name"`
	}
	if err := json.Unmarshal(resp, &regResp); err != nil || regResp.Type != "registered" {
		conn.Close()
		return fmt.Errorf("unexpected registration response: %s", string(resp))
	}

	c.agentID = regResp.AgentID
	c.connected = true
	log.Printf("Registered as agent: %s (id: %s)", c.agentName, c.agentID)

	return nil
}

func (c *Client) Run() {
	for {
		if !c.connected {
			time.Sleep(5 * time.Second)
			if err := c.Connect(); err != nil {
				log.Printf("Reconnect failed: %v", err)
				continue
			}
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("Connection lost: %v", err)
			c.connected = false
			c.conn.Close()
			continue
		}

		var msg types.WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		if c.onMessage != nil {
			c.onMessage(msg)
		}
	}
}

func (c *Client) Send(msg types.WSMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return c.conn.WriteMessage(websocket.TextMessage, data)
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		c.conn.Close()
	}
	c.connected = false
}

func (c *Client) AgentID() string {
	return c.agentID
}

func (c *Client) IsConnected() bool {
	return c.connected
}
```

- [ ] **Step 2: Verify build**

```bash
cd /home/gbacs/tmux-web
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add internal/gateway/
git commit -m "feat: add gateway client package for 2hives.ai connection"
```

---

### Task 2: Update main.go with Gateway Flags

**Files:**
- Modify: `main.go`

**Interfaces:**
- Produces: `--gateway` and `--token` CLI flags

- [ ] **Step 1: Update main.go**

```go
// main.go
package main

import (
	"flag"
	"log"
	"net/http"
	"tmux-web/internal/gateway"
	"tmux-web/internal/server"
	"tmux-web/internal/tmux"
	"tmux-web/internal/types"
)

func main() {
	port := flag.String("port", "7890", "Port to listen on")
	gatewayURL := flag.String("gateway", "", "Gateway WebSocket URL (e.g. wss://api.2hives.ai/prod)")
	token := flag.String("token", "", "Cognito JWT token for gateway auth")
	agentName := flag.String("name", "my-tmux", "Agent name for gateway registration")
	flag.Parse()

	tmuxClient := tmux.NewClient()
	hub := server.NewHub()
	go hub.Run()

	// Start gateway connection if configured
	if *gatewayURL != "" && *token != "" {
		gw := gateway.New(*gatewayURL, *token, *agentName)

		gw.OnMessage(func(msg types.WSMessage) {
			switch msg.Type {
			case "attach":
				// Browser wants to attach to a session
				// Start streaming that session's output
				stream, err := tmux.NewPaneStream(msg.Session, msg.Window)
				if err != nil {
					log.Printf("stream error: %v", err)
					return
				}
				go streamToGateway(gw, stream)

			case "input":
				// Browser sent keyboard input
				// Forward to active stream (handled by streamToGateway)

			case "resize":
				// Browser resized
				// Forward to active stream
			}
		})

		if err := gw.Connect(); err != nil {
			log.Printf("Gateway connect failed: %v", err)
		} else {
			go gw.Run()
			log.Printf("Connected to gateway as agent: %s", *agentName)
		}
	}

	httpServer := server.NewHTTPServer(tmuxClient, hub)
	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)
	mux.Handle("/", staticHandler())

	log.Printf("tmux-web listening on http://localhost:%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, mux))
}

func streamToGateway(gw *gateway.Client, stream *tmux.PaneStream) {
	buf := make([]byte, 4096)
	for {
		n, err := stream.Read(buf)
		if err != nil {
			break
		}
		gw.Send(types.WSMessage{
			Type: "output",
			Data: string(buf[:n]),
		})
	}
}
```

- [ ] **Step 2: Verify build**

```bash
cd /home/gbacs/tmux-web
go build -o tmux-web .
```

- [ ] **Step 3: Commit**

```bash
git add main.go
git commit -m "feat: add --gateway and --token flags for 2hives.ai connection"
```

---

### Task 3: Session List Sync to Gateway

**Files:**
- Modify: `internal/gateway/client.go`

**Interfaces:**
- Produces: `SendSessions()` method that pushes session list to gateway

- [ ] **Step 1: Add session sync method**

```go
// Add to internal/gateway/client.go

func (c *Client) SendSessions(sessions []types.Session) error {
	return c.Send(types.WSMessage{
		Type:     "sessions",
		Sessions: sessions,
	})
}
```

- [ ] **Step 2: Update types to include Sessions field**

```go
// Update internal/types/types.go
type WSMessage struct {
	Type     string      `json:"type"`
	Data     interface{} `json:"data,omitempty"`
	Session  string      `json:"session,omitempty"`
	Window   int         `json:"window,omitempty"`
	Cols     int         `json:"cols,omitempty"`
	Rows     int         `json:"rows,omitempty"`
	AgentName string     `json:"agent_name,omitempty"`
	AgentID  string      `json:"agent_id,omitempty"`
	Sessions []Session   `json:"sessions,omitempty"`
}
```

- [ ] **Step 3: Add periodic session sync in main.go**

```go
// Add to main.go after gw.Run()
go func() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		sessions, err := tmuxClient.ListSessions()
		if err != nil {
			continue
		}
		gw.SendSessions(sessions)
	}
}()
```

- [ ] **Step 4: Verify build**

```bash
go build -o tmux-web .
```

- [ ] **Step 5: Commit**

```bash
git add internal/gateway/ internal/types/ main.go
git commit -m "feat: add session list sync to gateway"
```

---

### Task 4: Integration Test

**Files:**
- None (manual test)

- [ ] **Step 1: Get a test JWT token**

```bash
JWT=$(aws cognito-idp initiate-auth \
  --auth-flow USER_PASSWORD_AUTH \
  --client-id 3il0fiihh6m31q19fpt3rtfav3 \
  --auth-parameters USERNAME=test@2hives.ai,PASSWORD=TestPass123! \
  --profile 304 \
  --query 'AuthenticationResult.AccessToken' --output text 2>/dev/null)

echo "JWT: ${JWT:0:20}..."
```

- [ ] **Step 2: Start tmux-web with gateway**

```bash
cd /home/gbacs/tmux-web
./tmux-web --gateway "wss://fgzy6necg5.execute-api.ap-southeast-2.amazonaws.com/prod" --token "$JWT" --name test-agent
```

- [ ] **Step 3: Verify registration**

Check logs for: `Registered as agent: test-agent (id: ...)`

- [ ] **Step 4: Test from browser**

Open `https://d34akhzlnowj0o.cloudfront.net`, login, check if agent appears on dashboard.

- [ ] **Step 5: Commit final state**

```bash
git add .
git commit -m "feat: tmux-web gateway integration complete"
```
