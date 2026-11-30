package response

import "github.com/disgoorg/disgo/discord"

func NewUser(m *discord.Member) *User {
	return &User{
		Identifier: m.User.ID.String(),
		Username:   m.User.Username,
		Nickname:   m.Nick,
	}
}
