package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/policy"
)

func (c *Client) AlertPolicies(x context.Context, team string) []policy.PolicyProps {
	r, e := c.userClient.Policy.ListAlertPolicies(
		x,
		&policy.ListAlertPoliciesRequest{TeamId: team},
	)
	errors.PanicOnError(e)

	return r.Policies
}
