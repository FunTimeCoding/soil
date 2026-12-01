package service

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
)

type View struct {
	Guilds   []discord.OAuth2Guild
	Guild    snowflake.ID
	Channels []discord.GuildChannel
	Channel  discord.Channel
	Messages []*message.Message
}
