package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Notifications(x context.Context) ([]*github.Notification, error) {
	result, _, e := c.client.Activity.ListNotifications(
		x,
		&github.NotificationListOptions{},
	)

	return result, refusal.Classify(e)
}
