package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) Tag(
	_ context.Context,
	_ string,
) (*tag.Tag, error) {
	return nil, c.Failure
}
