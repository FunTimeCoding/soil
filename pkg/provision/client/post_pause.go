package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
	"time"
)

func (c *Client) PostPause(
	x context.Context,
	reason string,
	end *time.Time,
) (client.Pause, error) {
	response, e := c.client.PostPauseWithResponse(
		x,
		client.PauseRequest{Reason: reason, Until: end},
	)

	if e != nil {
		if f := connection.Classify(e); f != nil {
			return client.Pause{}, f
		}

		return client.Pause{}, e
	}

	if response.StatusCode() != http.StatusOK || response.JSON200 == nil {
		return client.Pause{}, refusal.New(
			"post pause",
			response.HTTPResponse,
			response.Body,
		)
	}

	return *response.JSON200, nil
}
