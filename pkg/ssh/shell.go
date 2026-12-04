package ssh

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/ssh/constant"
	"github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/ssh/shell"
	"golang.org/x/crypto/ssh"
	"io"
)

func (c *Client) Shell(output io.Writer) (face.SSHShell, error) {
	d, e := c.dialed()

	if e != nil {
		return nil, e
	}

	s, f := d.NewSession()

	if f != nil {
		return nil, f
	}

	s.Stdout = output
	s.Stderr = output
	input, g := s.StdinPipe()

	if g != nil {
		errors.LogClose(s)

		return nil, g
	}

	if h := s.RequestPty(
		constant.TerminalType,
		constant.TerminalHeight,
		constant.TerminalWidth,
		ssh.TerminalModes{},
	); h != nil {
		errors.LogClose(s)

		return nil, h
	}

	if i := s.Shell(); i != nil {
		errors.LogClose(s)

		return nil, i
	}

	return shell.New(s, input), nil
}
