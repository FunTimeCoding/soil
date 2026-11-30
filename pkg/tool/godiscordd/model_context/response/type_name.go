package response

import (
	"github.com/disgoorg/disgo/discord"
	"strconv"
)

func typeName(t discord.ChannelType) string {
	switch t {
	case discord.ChannelTypeGuildText:
		return "text"
	case discord.ChannelTypeDM:
		return "dm"
	case discord.ChannelTypeGuildVoice:
		return "voice"
	case discord.ChannelTypeGroupDM:
		return "group_dm"
	case discord.ChannelTypeGuildCategory:
		return "category"
	case discord.ChannelTypeGuildNews:
		return "announcement"
	case discord.ChannelTypeGuildNewsThread,
		discord.ChannelTypeGuildPublicThread,
		discord.ChannelTypeGuildPrivateThread:

		return "thread"
	case discord.ChannelTypeGuildStageVoice:
		return "stage"
	case discord.ChannelTypeGuildForum:
		return "forum"
	case discord.ChannelTypeGuildMedia:
		return "media"
	}

	return strconv.Itoa(int(t))
}
