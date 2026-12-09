package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Setup(context.Context) (*response.Setup, error) {
	return response.NewSetup(), nil
}
