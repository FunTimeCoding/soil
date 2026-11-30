package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"godiscordd",
	"Discord messaging bridge",
	"godiscordd",
).WithInstructions(
	"Discord messaging through a bot account - the guilds it was invited into, their channels, messages, search, replies, reactions, and direct messages. Identifiers are strings; list_guilds and list_channels find them.",
)

const (
	ListGuilds        = "list_guilds"
	ListChannels      = "list_channels"
	GetChannel        = "get_channel"
	GetChannelHistory = "get_channel_history"
	SearchMessages    = "search_messages"
	SearchUsers       = "search_users"
	PostMessage       = "post_message"
	ReplyToMessage    = "reply_to_message"
	AddReaction       = "add_reaction"
	SendDirectMessage = "send_dm"

	DiscordPeer = "discord upstream"

	HistoryLimit = 30
)
