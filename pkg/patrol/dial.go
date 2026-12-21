package patrol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/ssh"
)

func (c *Client) dial(x context.Context) (*ssh.Client, error) {
	result := ssh.NewWithFile(
		c.user,
		c.host,
		c.keyDirectory,
		c.keyName,
		true,
	).WithKnownHosts(c.knownHosts).NoPanic()

	if e := result.Dial(x); e != nil {
		return nil, e
	}

	return result, nil
}
