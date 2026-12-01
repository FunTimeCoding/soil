package channel_page

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func MessageList(messages []*message.Message) gomponents.Node {
	var rows []gomponents.Node

	for i := len(messages) - 1; i >= 0; i-- {
		rows = append(rows, messageRow(messages[i]))
	}

	return html.Div(
		html.ID(constant.MessageListElement),
		html.Class(constant.MessageListClass),
		gomponents.Group(rows),
	)
}
