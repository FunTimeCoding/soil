package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/forwarding_rule"
)

func (c *Client) Forwards(x context.Context) []forwarding_rule.ForwardingRule {
	r, e := c.userClient.Forward.List(x, &forwarding_rule.ListRequest{})
	errors.PanicOnError(e)

	return r.ForwardingRule
}
