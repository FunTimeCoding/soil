package discord

import (
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) RecentMessages(
	channel snowflake.ID,
	limit int,
) ([]*message.Message, error) {
	if limit <= 0 || limit > constant.DiscordMessageMaxPerPage {
		limit = constant.DiscordMessageMaxPerPage
	}

	page, e := c.client.GetMessages(
		channel,
		0,
		0,
		0,
		limit,
		rest.WithCtx(c.context),
	)

	if e != nil {
		return nil, wrapError(e)
	}

	return message.NewSlice(page), nil
}
