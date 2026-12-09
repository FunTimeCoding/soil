package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
)

func (c *Client) PostReservation(
	_ context.Context,
	_ client.PostReservationJSONRequestBody,
) (*client.RegisterResponse, error) {
	return &client.RegisterResponse{}, c.Failure
}
