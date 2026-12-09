package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (c *Client) Views(context.Context) ([]*view.View, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.views, nil
}
