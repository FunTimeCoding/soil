package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) Pulse(
	x context.Context,
	sessionIdentifier string,
	body string,
) (bool, error) {
	return c.sendPulse(x, sessionIdentifier, body, client.Queued)
}
