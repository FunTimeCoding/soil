package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-telegram/bot/models"
)

func (c *Client) remember(
	x context.Context,
	m *models.Message,
) {
	if c.store == nil {
		return
	}

	if e := c.store.SaveChannel(x, m.Chat.ID, m.Chat.Title); !errors.Interrupted(e) {
		errors.Log(e)
	}

	if m.From == nil {
		return
	}

	if e := c.store.SaveUser(x, m.From.ID, m.From.Username); !errors.Interrupted(e) {
		errors.Log(e)
	}
}
