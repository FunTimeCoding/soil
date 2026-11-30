package response

import "github.com/disgoorg/disgo/discord"

func NewUserSlice(v []discord.Member) []*User {
	result := []*User{}

	for i := range v {
		result = append(result, NewUser(&v[i]))
	}

	return result
}
