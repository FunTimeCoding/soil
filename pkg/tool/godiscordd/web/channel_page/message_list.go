package channel_page

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"slices"
)

func MessageList(messages []*message.Message) gomponents.Node {
	var rows []gomponents.Node

	for _, message := range slices.Backward(messages) {
		rows = append(rows, messageRow(message))
	}

	return html.Div(
		html.ID(constant.MessageListElement),
		html.Class(constant.MessageListClass),
		gomponents.Group(rows),
	)
}
