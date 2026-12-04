package mock_client

import (
	"github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/ssh/mock_client/mock_shell"
	"io"
)

func (c *Client) Shell(output io.Writer) (face.SSHShell, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	result := mock_shell.New(output)

	if len(c.stream) > 0 {
		if e := result.Output(c.stream); e != nil {
			return nil, e
		}
	}

	c.Shells = append(c.Shells, result)

	return result, nil
}
