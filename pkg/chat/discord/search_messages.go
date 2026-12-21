package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) SearchMessages(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) ([]*message.Message, error) {
	if limit <= 0 || limit > constant.DiscordSearchMaxPerPage {
		limit = constant.DiscordSearchMaxPerPage
	}

	y, cancel := context.WithTimeout(x, constant.DiscordSearchWait)
	defer cancel()
	result, e := c.client.SearchGuildMessages(
		y,
		guild,
		discord.GuildMessagesSearch{Content: query, Limit: limit},
	)

	if e != nil {
		return nil, wrapError(e)
	}

	return message.NewSlice(result.Messages), nil
}
