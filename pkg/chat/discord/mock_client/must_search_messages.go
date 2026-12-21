package mock_client

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchMessages(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) []*message.Message {
	result, e := c.SearchMessages(x, guild, query, limit)
	errors.Panic(e)

	return result
}
