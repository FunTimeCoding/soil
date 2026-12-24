package telegram

import (
	"context"
	"github.com/go-telegram/bot/models"
)

func (c *Client) Self(x context.Context) (*models.BotFullInfo, error) {
	return c.bot.GetMe(x)
}
