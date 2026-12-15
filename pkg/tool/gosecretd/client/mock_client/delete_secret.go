package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"maps"
	"slices"
	"strings"
)

func (c *Client) DeleteSecret(
	_ context.Context,
	p *client.DeleteSecretParams,
) (*client.SecretPath, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	values, e := c.secret(p.Path)

	if e != nil {
		return nil, e
	}

	if len(values) > 0 {
		return nil, conflict.Format(
			constant.HoldsKeysFormat,
			p.Path,
			strings.Join(slices.Sorted(maps.Keys(values)), ", "),
		)
	}

	delete(c.Secrets, p.Path)

	return &client.SecretPath{Path: p.Path}, nil
}
