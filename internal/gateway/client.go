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

	regMsg := types.WSMessage{
		Type:      "register",
		Action:    "register",
		AgentName: c.agentName,
	}
	data, _ := json.Marshal(regMsg)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		conn.Close()
		return fmt.Errorf("register send failed: %w", err)
	}

	_, resp, err := conn.ReadMessage()
	if err != nil {
		conn.Close()
		return fmt.Errorf("register read failed: %w", err)
	}

	var regResp struct {
		Type      string `json:"type"`
		AgentID   string `json:"agent_id"`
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

func (c *Client) SendSessions(sessions []types.Session) error {
	return c.Send(types.WSMessage{
		Type:     "sessions",
		Sessions: sessions,
	})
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
