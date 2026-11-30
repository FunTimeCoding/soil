package discord

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
)

func (c *Client) SearchUsers(
	guild snowflake.ID,
	query string,
	limit int,
) ([]discord.Member, error) {
	if limit <= 0 || limit > constant.DiscordMemberMaxPerPage {
		limit = constant.DiscordMemberMaxPerPage
	}

	result, e := c.client.SearchMembers(
		guild,
		query,
		limit,
		rest.WithCtx(c.context),
	)

	return result, wrapError(e)
}
