package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/state"
)

func (c *Client) States(
	_ context.Context,
	_ string,
) ([]*state.State, error) {
	return nil, c.Failure
}
