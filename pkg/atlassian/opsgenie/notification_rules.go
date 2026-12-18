package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/notification"
)

func (c *Client) NotificationRules(x context.Context, user string) []notification.SimpleNotificationRuleResult {
	r, e := c.userClient.Notification.ListRule(
		x,
		&notification.ListRuleRequest{UserIdentifier: user},
	)
	errors.PanicOnError(e)

	return r.SimpleNotificationRules
}
