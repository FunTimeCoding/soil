package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/alias"
)

func (c *Client) Aliases(
	_ context.Context,
	_ string,
) ([]*alias.Alias, error) {
	return nil, c.Failure
}
