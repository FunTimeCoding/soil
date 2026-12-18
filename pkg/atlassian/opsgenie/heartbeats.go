package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/heartbeat"
)

func (c *Client) Heartbeats(x context.Context) []heartbeat.Heartbeat {
	r, e := c.userClient.Heartbeat.List(x)
	errors.PanicOnError(e)

	return r.Heartbeats
}
