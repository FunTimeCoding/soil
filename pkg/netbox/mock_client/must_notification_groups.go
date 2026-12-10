package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/notification_group"
)

func (c *Client) MustNotificationGroups(x context.Context) []*notification_group.Group {
	result, e := c.NotificationGroups(x)
	errors.PanicOnError(e)

	return result
}
