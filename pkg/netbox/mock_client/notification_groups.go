package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/notification_group"
)

func (c *Client) NotificationGroups(context.Context) ([]*notification_group.Group, error) {
	return nil, c.Failure
}
