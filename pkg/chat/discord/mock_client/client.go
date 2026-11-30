package mock_client

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

type Client struct {
	Failure  error
	Closed   int
	Deleted  []snowflake.ID
	Reacted  []string
	sequence snowflake.ID
	me       *discord.OAuth2User
	guilds   []discord.OAuth2Guild
	channels map[snowflake.ID][]discord.GuildChannel
	messages map[snowflake.ID][]discord.Message
	members  map[snowflake.ID][]discord.Member
}
