package teams

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/chat/teams/response"
	microsoftConstant "github.com/funtimecoding/soil/pkg/microsoft/constant"
)

func importMessages(v []response.Message) []*message.Message {
	result := make([]*message.Message, 0, len(v))

	for _, m := range v {
		if m.MessageType != microsoftConstant.TeamsMessageKind || m.Deleted != nil {
			continue
		}

		text := m.Body.Content

		if m.Body.ContentType == constant.TeamsHypertextContent {
			text = plainText(text)
		}

		v := message.New(m.Identifier, author(m.Sender), text)
		v.Created = m.Created
		v.Subject = m.Subject
		v.Replies = len(importMessages(m.Replies))
		v.Link = m.WebLocator
		result = append(result, v)
	}

	return result
}
