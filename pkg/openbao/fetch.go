package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/refusal"
	"github.com/openbao/openbao/api/v2"
)

func (c *Client) fetch(
	x context.Context,
	path string,
) (*api.Secret, error) {
	if e := c.authenticate(x); e != nil {
		return nil, e
	}

	result, e := c.client.Logical().ReadWithContext(x, path)

	if e != nil {
		return nil, fmt.Errorf("read %s: %w", path, refusal.Classify(e))
	}

	if result == nil {
		return nil, not_found.New(constant.PathKind, path)
	}

	return result, nil
}
