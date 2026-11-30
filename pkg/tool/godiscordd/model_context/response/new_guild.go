package response

import "github.com/disgoorg/disgo/discord"

func NewGuild(g *discord.OAuth2Guild) *Guild {
	return &Guild{Identifier: g.ID.String(), Name: g.Name}
}
