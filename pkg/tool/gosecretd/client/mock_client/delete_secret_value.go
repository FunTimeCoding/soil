package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"maps"
	"slices"
)

func (c *Client) DeleteSecretValue(
	_ context.Context,
	p *client.DeleteSecretValueParams,
) (*client.SecretKeys, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	values, e := c.secret(p.Path)

	if e != nil {
		return nil, e
	}

	if _, okay := values[p.Key]; !okay {
		return nil, not_found.New(constant.KeyKind, p.Key)
	}

	kept := maps.Clone(values)
	delete(kept, p.Key)
	c.Secrets[p.Path] = kept

	return &client.SecretKeys{Keys: slices.Sorted(maps.Keys(kept))}, nil
}
