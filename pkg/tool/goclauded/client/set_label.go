package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) SetLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
	value string,
	from string,
) error {
	_, e := c.PostSessionLabel(
		x,
		sessionIdentifier,
		client.PostSessionLabelJSONRequestBody{
			Key:   key,
			Value: &value,
			From:  &from,
		},
	)

	return e
}
