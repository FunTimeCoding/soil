package discord

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"time"
)

func (c *Client) Messages(
	x context.Context,
	channel snowflake.ID,
	since time.Time,
) ([]*message.Message, error) {
	var result []discord.Message
	after := constant.DiscordEarliestCursor

	if since.UnixMilli() > snowflake.Epoch {
		after = max(after, snowflake.New(since)-1)
	}

	for range constant.DiscordFeedPageLimit {
		page, e := c.client.GetMessages(
			channel,
			0,
			0,
			after,
			constant.DiscordMessageMaxPerPage,
			rest.WithCtx(x),
		)

		if e != nil {
			return nil, wrapError(e)
		}

		result = append(result, page...)

		for _, m := range page {
			after = max(after, m.ID)
		}

		if len(page) < constant.DiscordMessageMaxPerPage {
			break
		}
	}

	return message.NewSlice(result), nil
}
