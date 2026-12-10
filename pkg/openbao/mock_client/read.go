package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"maps"
)

func (c *Client) Read(
	_ context.Context,
	path string,
) (map[string]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	values, okay := c.secrets[path]

	if !okay {
		return nil, not_found.New(constant.SecretKind, path)
	}

	return maps.Clone(values), nil
}
