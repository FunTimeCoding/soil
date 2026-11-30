package response

import "github.com/disgoorg/disgo/discord"

func NewChannelSlice(v []discord.GuildChannel) []*Channel {
	result := []*Channel{}

	for _, h := range v {
		result = append(result, NewChannel(h))
	}

	return result
}
