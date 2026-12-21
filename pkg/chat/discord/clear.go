package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) Clear(x context.Context, channel snowflake.ID) (int, error) {
	var deleted int

	for range constant.DiscordClearBatchLimit {
		page, e := c.client.GetMessages(
			channel,
			0,
			0,
			0,
			constant.DiscordMessageMaxPerPage,
			rest.WithCtx(x),
		)

		if e != nil {
			return deleted, wrapError(e)
		}

		if len(page) == 0 {
			return deleted, nil
		}

		for _, m := range page {
			f := c.DeleteMessage(x, channel, m.ID)

			if not_found.Is(f) {
				continue
			}

			if f != nil {
				return deleted, f
			}

			deleted++
		}
	}

	return deleted, nil
}
