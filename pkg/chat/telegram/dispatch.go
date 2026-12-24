package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (c *Client) dispatch(
	x context.Context,
	_ *bot.Bot,
	u *models.Update,
) {
	if u.Message == nil {
		return
	}

	c.remember(x, u.Message)

	if c.receive != nil {
		c.receive(x, message.New(u.Message))
	}
}
