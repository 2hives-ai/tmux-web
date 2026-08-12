package tmux

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/creack/pty"
)

type PaneStream struct {
	cmd    *exec.Cmd
	pty    *os.File
	closed bool
}

func NewPaneStream(session string, window int) (*PaneStream, error) {
	target := session
	if window > 0 {
		target = fmt.Sprintf("%s:%d", session, window)
	}

	cmd := exec.Command("tmux", "attach-session", "-t", target)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to start tmux attach: %w", err)
	}

	return &PaneStream{
		cmd: cmd,
		pty: ptmx,
	}, nil
}

func (ps *PaneStream) Read(buf []byte) (int, error) {
	return ps.pty.Read(buf)
}

func (ps *PaneStream) Write(data []byte) (int, error) {
	return ps.pty.Write(data)
}

func (ps *PaneStream) Resize(cols, rows int) error {
	return pty.Setsize(ps.pty, &pty.Winsize{
		Rows: uint16(rows),
		Cols: uint16(cols),
	})
}

func (ps *PaneStream) Close() error {
	if ps.closed {
		return nil
	}
	ps.closed = true
	ps.pty.Close()
	ps.cmd.Process.Kill()
	return ps.cmd.Wait()
}

func (ps *PaneStream) Wait() error {
	return ps.cmd.Wait()
}
