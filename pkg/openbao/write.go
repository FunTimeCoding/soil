package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/openbao/refusal"
	"github.com/openbao/openbao/api/v2"
)

func (c *Client) write(
	x context.Context,
	path string,
	body map[string]any,
) (*api.Secret, error) {
	if e := c.authenticate(x); e != nil {
		return nil, e
	}

	result, e := c.client.Logical().WriteWithContext(x, path, body)

	if e != nil {
		return nil, fmt.Errorf("write %s: %w", path, refusal.Classify(e))
	}

	if result == nil {
		return nil, fmt.Errorf("write %s: empty answer", path)
	}

	return result, nil
}
