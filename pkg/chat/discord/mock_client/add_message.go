package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

func (c *Client) AddMessage(
	channel snowflake.ID,
	identifier snowflake.ID,
	content string,
) {
	c.messages[channel] = append(
		c.messages[channel],
		discord.Message{
			ID:        identifier,
			ChannelID: channel,
			Content:   content,
			CreatedAt: identifier.Time(),
		},
	)
}
