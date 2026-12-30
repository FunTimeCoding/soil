package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/refusal"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) DeleteKey(
	x context.Context,
	mount string,
	identifier string,
) error {
	if e := c.authenticate(x); e != nil {
		return e
	}

	path := join.Slash([]string{mount, constant.KeyPath, identifier})

	if _, e := c.client.Logical().DeleteWithContext(x, path); e != nil {
		return fmt.Errorf("delete %s: %w", path, refusal.Classify(e))
	}

	return nil
}
