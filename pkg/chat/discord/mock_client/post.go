package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

func (c *Client) Post(
	x context.Context,
	channel snowflake.ID,
	create discord.MessageCreate,
) (*message.Message, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.sequence++
	m := discord.Message{
		ID:               c.sequence,
		ChannelID:        channel,
		Content:          create.Content,
		Author:           c.me.User,
		CreatedAt:        c.sequence.Time(),
		MessageReference: create.MessageReference,
	}
	c.messages[channel] = append(c.messages[channel], m)

	return message.New(&m), nil
}
