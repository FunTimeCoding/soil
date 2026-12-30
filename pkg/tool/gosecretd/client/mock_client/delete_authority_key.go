package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
)

func (c *Client) DeleteAuthorityKey(
	x context.Context,
	key string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return c.Failure
	}

	return c.Vault.DeleteKey(x, constant.FixtureMount, key)
}
