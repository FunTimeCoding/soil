package channel_page

import "github.com/disgoorg/disgo/discord"

func readable(c discord.Channel) bool {
	switch c.Type() {
	case discord.ChannelTypeGuildText, discord.ChannelTypeGuildNews:
		return true
	}

	return false
}
