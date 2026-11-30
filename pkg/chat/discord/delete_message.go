package discord

import (
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) DeleteMessage(
	channel snowflake.ID,
	message snowflake.ID,
) error {
	return wrapError(
		c.client.DeleteMessage(channel, message, rest.WithCtx(c.context)),
	)
}
