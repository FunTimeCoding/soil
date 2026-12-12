package proxmox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) AwaitTask(
	x context.Context,
	t *proxmox.Task,
	seconds int,
) error {
	e := t.WaitFor(x, seconds)

	if proxmox.IsTimeout(e) {
		return timeout.Format(
			"proxmox task %s still running after %ds",
			t.UPID,
			seconds,
		)
	}

	if e != nil {
		return e
	}

	if t.IsFailed {
		return fmt.Errorf("%s", t.ExitStatus)
	}

	return nil
}
