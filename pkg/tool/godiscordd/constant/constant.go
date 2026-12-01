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

	HistoryLimit    = 30
	WebHistoryLimit = 50

	GuildParameter   = "guild"
	ChannelParameter = "channel"
	MessageField     = "message"

	GuildsPath   = "/guilds"
	ChannelsPart = "/channels"
	MessagesPart = "/messages"

	ChannelTitle       = "Channels"
	SendLabel          = "Send"
	ChannelPlaceholder = "Select a channel"
	EmptyGuilds        = "The bot is in no guild yet."

	LayoutClass        = "discord-layout"
	RailClass          = "guild-rail"
	PillClass          = "guild-pill"
	ChannelListClass   = "channel-list"
	CategoryClass      = "channel-category"
	ChannelLinkClass   = "channel-link"
	PanelClass         = "message-panel"
	PanelHeaderClass   = "panel-header"
	PlaceholderClass   = "panel-placeholder"
	MessageListClass   = "message-list"
	MessageClass       = "message"
	AvatarClass        = "message-avatar"
	MessageHeadClass   = "message-head"
	MessageTimeClass   = "message-time"
	MessageReplyClass  = "message-reply"
	MessageTextClass   = "message-content"
	ComposeClass       = "compose"
	MessageListElement = "messages"
	MessageListTarget  = "#messages"
	ReplyMarker        = "↪ "
	ReplyExcerpt       = 80

	StillIconLocator   = "https://cdn.discordapp.com/icons/%s/%s.png?size=96"
	StillAvatarLocator = "https://cdn.discordapp.com/avatars/%s/%s.png?size=80"
)
