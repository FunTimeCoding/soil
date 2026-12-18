package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/policy"
)

func (c *Client) NotificationPolicies(x context.Context, team string) []policy.PolicyProps {
	r, e := c.userClient.Policy.ListNotificationPolicies(
		x,
		&policy.ListNotificationPoliciesRequest{TeamId: team},
	)
	errors.PanicOnError(e)

	return r.Policies
}
