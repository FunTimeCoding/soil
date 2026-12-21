package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"strings"
)

func (c *Client) SearchMessages(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) ([]*message.Message, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []discord.Message

	for _, h := range c.channels[guild] {
		for _, m := range c.messages[h.ID()] {
			if strings.Contains(m.Content, query) && len(result) < limit {
				result = append(result, m)
			}
		}
	}

	return message.NewSlice(result), nil
}
