package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) DirectMessage(
	user snowflake.ID,
	text string,
) (*message.Message, error) {
	return c.PostSimple(user, text)
}
