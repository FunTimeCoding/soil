package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/refusal"
)

func (c *Client) Delete(
	x context.Context,
	path string,
) error {
	if e := c.authenticate(x); e != nil {
		return e
	}

	if e := c.client.KVv2(constant.Mount).DeleteMetadata(x, path); e != nil {
		return fmt.Errorf("delete secret: %w", refusal.Classify(e))
	}

	return nil
}
