package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/escalation"
)

func (c *Client) Escalations(x context.Context) []escalation.Escalation {
	r, e := c.userClient.Escalation.List(x)
	errors.PanicOnError(e)

	return r.Escalations
}
