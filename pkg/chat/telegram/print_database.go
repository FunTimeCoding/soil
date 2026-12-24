package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func (c *Client) PrintDatabase(x context.Context) error {
	if c.store == nil {
		return nil
	}

	f := constant.TelegramFormat
	channels, e := c.store.Channels(x)

	if e != nil {
		return e
	}

	console.Line("Channels:")

	for _, h := range channels {
		console.Line(h.Format(f))
	}

	users, g := c.store.Users(x)

	if g != nil {
		return g
	}

	console.Line()
	console.Line("Users:")

	for _, u := range users {
		console.Line(u.Format(f))
	}

	return nil
}
