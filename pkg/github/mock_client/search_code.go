package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/code"
)

func (c *Client) SearchCode(
	_ context.Context,
	_ string,
	_ ...any,
) ([]*code.Code, error) {
	return nil, c.Failure
}
