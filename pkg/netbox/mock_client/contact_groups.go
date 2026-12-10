package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact_group"
)

func (c *Client) ContactGroups(context.Context) ([]*contact_group.Group, error) {
	return nil, c.Failure
}
