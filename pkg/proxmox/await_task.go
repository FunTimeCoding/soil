package proxmox

import (
	"context"
	"fmt"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) AwaitTask(
	x context.Context,
	t *proxmox.Task,
	seconds int,
) error {
	e := t.WaitFor(x, seconds)

	if e != nil {
		return e
	}

	if t.IsFailed {
		return fmt.Errorf("%s", t.ExitStatus)
	}

	return nil
}
