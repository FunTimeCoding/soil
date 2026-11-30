package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) PostSimple(
	channel snowflake.ID,
	text string,
) (*message.Message, error) {
	return c.Post(channel, discord.MessageCreate{Content: text})
}
