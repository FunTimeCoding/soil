package telegram

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (c *Client) Reply(
	x context.Context,
	m *message.Message,
	text string,
) error {
	_, e := c.bot.SendMessage(
		x,
		&bot.SendMessageParams{
			ChatID:          m.Raw.Chat.ID,
			Text:            text,
			ReplyParameters: &models.ReplyParameters{MessageID: m.Raw.ID},
		},
	)

	return e
}
