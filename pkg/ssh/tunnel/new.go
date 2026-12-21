package tunnel

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/ssh"
)

func New(
	c *ssh.Client,
	target string,
) *Tunnel {
	return &Tunnel{client: c, target: target, scope: cancel_scope.New()}
}
