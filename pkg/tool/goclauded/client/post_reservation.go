package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) PostReservation(
	x context.Context,
	body client.PostReservationJSONRequestBody,
) (*client.RegisterResponse, error) {
	r, e := c.generated.PostReservationWithResponse(x, body)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("post reservation", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
