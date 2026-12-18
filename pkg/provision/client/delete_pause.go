package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) DeletePause(x context.Context) error {
	response, e := c.client.DeletePauseWithResponse(x)

	if e != nil {
		if f := connection.Classify(e); f != nil {
			return f
		}

		return e
	}

	if response.StatusCode() != http.StatusNoContent {
		return refusal.New("delete pause", response.HTTPResponse, response.Body)
	}

	return nil
}
