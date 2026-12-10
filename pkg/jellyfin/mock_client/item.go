package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/jellyfin/constant"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
)

func (c *Client) Item(
	_ context.Context,
	identifier string,
) (*item.Item, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, i := range c.items {
		if i.Identifier == identifier {
			return i, nil
		}
	}

	return nil, not_found.New(constant.ItemKind, identifier)
}
