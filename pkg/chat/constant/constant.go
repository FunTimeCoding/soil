package constant

import (
	"github.com/disgoorg/snowflake/v2"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"time"
)

const (
	DeleteLoopArgument = "delete-loop"

	DiscordTokenEnvironment = "DISCORD_TOKEN"

	DiscordHost      = "discord.com"
	DiscordApiPath   = "/api/v%d"
	DiscordUserAgent = "DiscordBot (%s, %s)"

	DiscordMessagePageLimit int = 100
	DiscordGuildPageLimit   int = 200
	DiscordClearBatchLimit  int = 20
	DiscordFeedPageLimit    int = 20
	DiscordSearchPageLimit  int = 25
	DiscordMemberPageLimit  int = 1000

	DiscordSearchWait = 30 * time.Second

	DiscordEarliestCursor snowflake.ID = 1

	MattermostHostEnvironment     = "MATTERMOST_HOST"
	MattermostTokenEnvironment    = "MATTERMOST_TOKEN"
	MattermostTeamEnvironment     = "MATTERMOST_TEAM"
	MattermostChannelEnvironment  = "MATTERMOST_CHANNEL"
	MattermostInsecureEnvironment = "MATTERMOST_INSECURE"

	MattermostCommandTokenField = "token" // #nosec G101

	MattermostPageSize  int = 1000
	MattermostPageLimit int = 200

	MattermostFeedPageSize     int = 1000
	MattermostFeedPageLimit    int = 20
	MattermostClearBatchSize   int = 1000
	MattermostClearBatchLimit  int = 20
	MattermostCollapsedThreads     = false

	MattermostEmptyEntityTag = ""
	MattermostUserQueryUnset = "a user query names no criterion"

	MattermostChannelQueryUnset = "a channel query names no criterion"
	MattermostChannelTeamless   = "a channel name needs a team and the client has none"

	MattermostSocketWait = 5 * time.Second

	MattermostKeepAlive = 25 * time.Second
	MattermostPingWait  = time.Second

	MattermostEventChannelClosed = "event channel closed"
	MattermostPingTimeout        = "ping timeout"

	MattermostPostField     = "post"
	MattermostReactionField = "reaction"
	MattermostFileField     = "file"

	MattermostDoneReaction      = "white_check_mark"
	MattermostProgressReaction  = "construction"
	MattermostWaitingReaction   = "hourglass_flowing_sand"
	MattermostForwardedReaction = "repeat"
	MattermostThreadReaction    = "thread"

	TelegramTokenEnvironment    = "TELEGRAM_TOKEN"
	TelegramChannelEnvironment  = "TELEGRAM_CHANNEL"
	TelegramDatabaseEnvironment = "TELEGRAM_DATABASE"
)

var (
	DiscordFormat    = consoleConstant.ExtendedColorFormat.Copy()
	MattermostFormat = consoleConstant.ExtendedColorFormat.Copy()
	TelegramFormat   = consoleConstant.ColorFormat.Copy()
)
