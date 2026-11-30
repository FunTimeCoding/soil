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

	DiscordMessageMaxPerPage int = 100
	DiscordGuildMaxPerPage   int = 200
	DiscordClearBatchLimit   int = 20
	DiscordSinceChunkLimit   int = 20
	DiscordSearchMaxPerPage  int = 25
	DiscordMemberMaxPerPage  int = 1000

	DiscordSearchWait = 30 * time.Second

	DiscordEarliestCursor snowflake.ID = 1

	MattermostHostEnvironment     = "MATTERMOST_HOST"
	MattermostTokenEnvironment    = "MATTERMOST_TOKEN"
	MattermostTeamEnvironment     = "MATTERMOST_TEAM"
	MattermostChannelEnvironment  = "MATTERMOST_CHANNEL"
	MattermostInsecureEnvironment = "MATTERMOST_INSECURE"

	MattermostPerPage    int = 1000
	MattermostMaxPerPage int = 200

	MattermostSinceChunkThreshold int = 1000
	MattermostSinceChunkLimit     int = 20
	MattermostClearBatchSize      int = 1000
	MattermostClearBatchLimit     int = 20
	MattermostCollapsedThreads        = false

	MattermostEmptyEntityTag = ""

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
