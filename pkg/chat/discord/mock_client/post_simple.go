package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) PostSimple(
	x context.Context,
	channel snowflake.ID,
	text string,
) (*message.Message, error) {
	return c.Post(x, channel, discord.MessageCreate{Content: text})
}
