package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_link"
)

func (c *Client) CustomLinks(context.Context) ([]*custom_link.Link, error) {
	return nil, c.Failure
}
