package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/user"
)

func (c *Client) Users(context.Context) ([]*user.User, error) {
	return nil, c.Failure
}
