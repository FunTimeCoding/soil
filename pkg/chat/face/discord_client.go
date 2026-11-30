package face

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"time"
)

type DiscordClient interface {
	Channel(identifier snowflake.ID) (discord.Channel, error)
	Channels(guild snowflake.ID) ([]discord.GuildChannel, error)
	Clear(channel snowflake.ID) (int, error)
	Close()
	DeleteMessage(
		channel snowflake.ID,
		message snowflake.ID,
	) error
	DirectMessage(
		user snowflake.ID,
		text string,
	) (*message.Message, error)
	Guilds() ([]discord.OAuth2Guild, error)
	Host() string
	Me() (*discord.OAuth2User, error)
	Message(
		channel snowflake.ID,
		identifier snowflake.ID,
	) (*message.Message, error)
	Messages(
		channel snowflake.ID,
		since time.Time,
	) ([]*message.Message, error)
	MustChannel(identifier snowflake.ID) discord.Channel
	MustChannels(guild snowflake.ID) []discord.GuildChannel
	MustClear(channel snowflake.ID) int
	MustDeleteMessage(
		channel snowflake.ID,
		message snowflake.ID,
	)
	MustDirectMessage(
		user snowflake.ID,
		text string,
	) *message.Message
	MustGuilds() []discord.OAuth2Guild
	MustMe() *discord.OAuth2User
	MustMessage(
		channel snowflake.ID,
		identifier snowflake.ID,
	) *message.Message
	MustMessages(
		channel snowflake.ID,
		since time.Time,
	) []*message.Message
	MustPost(
		channel snowflake.ID,
		create discord.MessageCreate,
	) *message.Message
	MustPostSimple(
		channel snowflake.ID,
		text string,
	) *message.Message
	MustReact(
		m *message.Message,
		emoji string,
	)
	MustRecentMessages(
		channel snowflake.ID,
		limit int,
	) []*message.Message
	MustReply(
		m *message.Message,
		text string,
	) *message.Message
	MustSearchMessages(
		guild snowflake.ID,
		query string,
		limit int,
	) []*message.Message
	MustSearchUsers(
		guild snowflake.ID,
		query string,
		limit int,
	) []discord.Member
	Post(
		channel snowflake.ID,
		create discord.MessageCreate,
	) (*message.Message, error)
	PostSimple(
		channel snowflake.ID,
		text string,
	) (*message.Message, error)
	React(
		m *message.Message,
		emoji string,
	) error
	Reachable(x context.Context) error
	RecentMessages(
		channel snowflake.ID,
		limit int,
	) ([]*message.Message, error)
	Reply(
		m *message.Message,
		text string,
	) (*message.Message, error)
	SearchMessages(
		guild snowflake.ID,
		query string,
		limit int,
	) ([]*message.Message, error)
	SearchUsers(
		guild snowflake.ID,
		query string,
		limit int,
	) ([]discord.Member, error)
}
