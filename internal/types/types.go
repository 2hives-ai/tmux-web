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
	Type      string      `json:"type"`
	Action    string      `json:"action,omitempty"`
	AgentName string      `json:"agent_name,omitempty"`
	AgentID   string      `json:"agent_id,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Session   string      `json:"session,omitempty"`
	Sessions  []Session   `json:"sessions,omitempty"`
	Window    int         `json:"window,omitempty"`
	Cols      int         `json:"cols,omitempty"`
	Rows      int         `json:"rows,omitempty"`
}
