package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (c *Client) View(
	_ context.Context,
	identifier int,
) (*view.View, error) {
	if c.Failure != nil {
		return view.Stub(), c.Failure
	}

	for _, v := range c.views {
		if v.Identifier == identifier {
			return v, nil
		}
	}

	return view.Stub(), not_found.New("view", identifier)
}
