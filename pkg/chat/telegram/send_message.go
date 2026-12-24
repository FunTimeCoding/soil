package telegram

import (
	"context"
	"github.com/go-telegram/bot"
)

func (c *Client) SendMessage(
	x context.Context,
	chat int64,
	text string,
) error {
	_, e := c.bot.SendMessage(
		x,
		&bot.SendMessageParams{ChatID: chat, Text: text},
	)

	return e
}
