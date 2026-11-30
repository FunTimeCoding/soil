package mock_client

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchMessages(
	guild snowflake.ID,
	query string,
	limit int,
) []*message.Message {
	result, e := c.SearchMessages(guild, query, limit)
	errors.PanicOnError(e)

	return result
}
