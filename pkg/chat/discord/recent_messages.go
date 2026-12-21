package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) RecentMessages(
	x context.Context,
	channel snowflake.ID,
	limit int,
) ([]*message.Message, error) {
	if limit <= 0 || limit > constant.DiscordMessageMaxPerPage {
		limit = constant.DiscordMessageMaxPerPage
	}

	page, e := c.client.GetMessages(channel, 0, 0, 0, limit, rest.WithCtx(x))

	if e != nil {
		return nil, wrapError(e)
	}

	return message.NewSlice(page), nil
}
