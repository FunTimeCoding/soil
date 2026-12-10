package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/user_group"
)

func (c *Client) UserGroups(context.Context) ([]*user_group.Group, error) {
	return nil, c.Failure
}
