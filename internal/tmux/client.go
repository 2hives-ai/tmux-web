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
