package message

import "github.com/disgoorg/disgo/discord"

func New(m *discord.Message) *Message {
	return &Message{
		Identifier: m.ID,
		Channel:    m.ChannelID,
		Author:     m.Author.Username,
		Content:    m.Content,
		Create:     m.CreatedAt,
		Raw:        m,
	}
}
