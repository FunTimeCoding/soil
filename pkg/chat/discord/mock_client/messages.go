package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"time"
)

func (c *Client) Messages(
	x context.Context,
	channel snowflake.ID,
	since time.Time,
) ([]*message.Message, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []discord.Message

	for _, m := range c.messages[channel] {
		if !m.CreatedAt.Before(since) {
			result = append(result, m)
		}
	}

	return message.NewSlice(result), nil
}
