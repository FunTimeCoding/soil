package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) GetStatus(x context.Context) (client.Status, error) {
	response, e := c.client.GetStatusWithResponse(x)

	if e != nil {
		if f := connection.Classify(e); f != nil {
			return client.Status{}, f
		}

		return client.Status{}, e
	}

	if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
		return client.Status{}, refusal.New(
			"get status",
			response.HTTPResponse,
			response.Body,
		)
	}

	return *response.JSON200, nil
}
