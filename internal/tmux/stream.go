package tmux

import (
	"fmt"
	"io"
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
		target = fmt.Sprintf("%s:%d", session, window)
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
	ps.cmd.Process.Kill()
	return ps.cmd.Wait()
}
