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
	if sessions == nil {
		t.Fatal("ListSessions returned nil")
	}
	t.Logf("Found %d sessions", len(sessions))
}

func TestNewAndKillSession(t *testing.T) {
	c := NewClient()

	err := c.NewSession("test-tmux-web")
	if err != nil {
		t.Fatalf("NewSession failed: %v", err)
	}

	sessions, _ := c.ListSessions()
	found := false
	for _, s := range sessions {
		if s.Name == "test-tmux-web" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("New session not found in list")
	}

	err = c.KillSession("test-tmux-web")
	if err != nil {
		t.Fatalf("KillSession failed: %v", err)
	}
}
