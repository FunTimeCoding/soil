package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) SearchMessages(
	guild snowflake.ID,
	query string,
	limit int,
) ([]*message.Message, error) {
	if limit <= 0 || limit > constant.DiscordSearchMaxPerPage {
		limit = constant.DiscordSearchMaxPerPage
	}

	x, cancel := context.WithTimeout(c.context, constant.DiscordSearchWait)
	defer cancel()
	result, e := c.client.SearchGuildMessages(
		x,
		guild,
		discord.GuildMessagesSearch{Content: query, Limit: limit},
	)

	if e != nil {
		return nil, wrapError(e)
	}

	return message.NewSlice(result.Messages), nil
}
