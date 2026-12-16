package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) sendPulse(
	x context.Context,
	sessionIdentifier string,
	body string,
	d client.Delivery,
) (bool, error) {
	r, e := c.PostSessionPulse(
		x,
		sessionIdentifier,
		client.PostSessionPulseJSONRequestBody{Body: body, Delivery: &d},
	)

	if e != nil {
		return false, e
	}

	return r.Immediate, nil
}
