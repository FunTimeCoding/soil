package response

import "github.com/disgoorg/disgo/discord"

func NewChannel(h discord.Channel) *Channel {
	result := &Channel{
		Identifier: h.ID().String(),
		Name:       h.Name(),
		Type:       typeName(h.Type()),
	}

	if g, okay := h.(discord.GuildChannel); okay && g.ParentID() != nil {
		result.Parent = new(g.ParentID().String())
	}

	return result
}
