package face

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"time"
)

type DiscordClient interface {
	Channel(x context.Context, identifier snowflake.ID) (discord.Channel, error)
	Channels(x context.Context, guild snowflake.ID) ([]discord.GuildChannel, error)
	Clear(x context.Context, channel snowflake.ID) (int, error)
	Close()
	DeleteMessage(
		x context.Context,
		channel snowflake.ID,
		message snowflake.ID,
	) error
	DirectMessage(
		x context.Context,
		user snowflake.ID,
		text string,
	) (*message.Message, error)
	Guilds(x context.Context) ([]discord.OAuth2Guild, error)
	Host() string
	Me(x context.Context) (*discord.OAuth2User, error)
	Message(
		x context.Context,
		channel snowflake.ID,
		identifier snowflake.ID,
	) (*message.Message, error)
	Messages(
		x context.Context,
		channel snowflake.ID,
		since time.Time,
	) ([]*message.Message, error)
	MustChannel(x context.Context, identifier snowflake.ID) discord.Channel
	MustChannels(x context.Context, guild snowflake.ID) []discord.GuildChannel
	MustClear(x context.Context, channel snowflake.ID) int
	MustDeleteMessage(
		x context.Context,
		channel snowflake.ID,
		message snowflake.ID,
	)
	MustDirectMessage(
		x context.Context,
		user snowflake.ID,
		text string,
	) *message.Message
	MustGuilds(x context.Context) []discord.OAuth2Guild
	MustMe(x context.Context) *discord.OAuth2User
	MustMessage(
		x context.Context,
		channel snowflake.ID,
		identifier snowflake.ID,
	) *message.Message
	MustMessages(
		x context.Context,
		channel snowflake.ID,
		since time.Time,
	) []*message.Message
	MustPost(
		x context.Context,
		channel snowflake.ID,
		create discord.MessageCreate,
	) *message.Message
	MustPostSimple(
		x context.Context,
		channel snowflake.ID,
		text string,
	) *message.Message
	MustReact(
		x context.Context,
		m *message.Message,
		emoji string,
	)
	MustRecentMessages(
		x context.Context,
		channel snowflake.ID,
		limit int,
	) []*message.Message
	MustReply(
		x context.Context,
		m *message.Message,
		text string,
	) *message.Message
	MustSearchMessages(
		x context.Context,
		guild snowflake.ID,
		query string,
		limit int,
	) []*message.Message
	MustSearchUsers(
		x context.Context,
		guild snowflake.ID,
		query string,
		limit int,
	) []discord.Member
	Post(
		x context.Context,
		channel snowflake.ID,
		create discord.MessageCreate,
	) (*message.Message, error)
	PostSimple(
		x context.Context,
		channel snowflake.ID,
		text string,
	) (*message.Message, error)
	React(
		x context.Context,
		m *message.Message,
		emoji string,
	) error
	Reachable(x context.Context) error
	RecentMessages(
		x context.Context,
		channel snowflake.ID,
		limit int,
	) ([]*message.Message, error)
	Reply(
		x context.Context,
		m *message.Message,
		text string,
	) (*message.Message, error)
	SearchMessages(
		x context.Context,
		guild snowflake.ID,
		query string,
		limit int,
	) ([]*message.Message, error)
	SearchUsers(
		x context.Context,
		guild snowflake.ID,
		query string,
		limit int,
	) ([]discord.Member, error)
}
