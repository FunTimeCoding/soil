package message

import "github.com/anthropics/anthropic-sdk-go/v2"

func (m *Message) CachedParameter(p anthropic.CacheControlEphemeralParam) anthropic.MessageParam {
	return roleMessage(
		m.Role,
		anthropic.ContentBlockParamUnion{
			OfText: &anthropic.TextBlockParam{
				Text:         m.Content,
				CacheControl: p,
			},
		},
	)
}
