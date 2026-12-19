package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/notification_group"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) NotificationGroups(x context.Context) ([]*notification_group.Group, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.NotificationGroup, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasNotificationGroupsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return notification_group.NewSlice(rows), nil
}
