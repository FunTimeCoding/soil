package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
)

func (c *Client) Channel(x context.Context, name string) (*channel.Channel, error) {
	if c.store == nil {
		return nil, nil
	}

	return c.store.Channel(x, name)
}
