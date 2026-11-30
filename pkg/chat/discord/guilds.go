package discord

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/constant"
)

func (c *Client) Guilds() ([]discord.OAuth2Guild, error) {
	var result []discord.OAuth2Guild
	var after snowflake.ID

	for {
		page, e := c.client.GetCurrentUserGuilds(
			"",
			0,
			after,
			constant.DiscordGuildMaxPerPage,
			0,
			false,
			rest.WithCtx(c.context),
		)

		if e != nil {
			return nil, wrapError(e)
		}

		result = append(result, page...)

		if len(page) < constant.DiscordGuildMaxPerPage {
			return result, nil
		}

		after = page[len(page)-1].ID
	}
}
