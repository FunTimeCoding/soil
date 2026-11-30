package response

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func NewMessage(m *message.Message) *Message {
	result := &Message{
		Identifier: m.Identifier.String(),
		Channel:    m.Channel.String(),
		Author:     m.Author,
		Content:    m.Content,
		Time:       m.Create.Format(timeConstant.DateMinute),
	}

	if r := m.Raw.MessageReference; r != nil && r.MessageID != nil {
		result.Reply = new(r.MessageID.String())
	}

	return result
}
