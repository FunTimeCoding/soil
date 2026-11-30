package response

import "github.com/disgoorg/disgo/discord"

func NewGuildSlice(v []discord.OAuth2Guild) []*Guild {
	result := []*Guild{}

	for i := range v {
		result = append(result, NewGuild(&v[i]))
	}

	return result
}
