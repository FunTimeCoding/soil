package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/integration"
)

func (c *Client) Integrations(x context.Context) []integration.GenericFields {
	r, e := c.userClient.Integration.List(x)
	errors.PanicOnError(e)

	return r.Integrations
}
