package patrol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/ssh"
)

func (c *Client) dial(x context.Context) (*ssh.Client, error) {
	result := ssh.New(
		c.user,
		c.host,
		true,
		ssh.WithKeyFile(c.keyDirectory, c.keyName),
	).WithKnownHosts(c.knownHosts).NoPanic()

	if e := result.Dial(x); e != nil {
		return nil, e
	}

	return result, nil
}
