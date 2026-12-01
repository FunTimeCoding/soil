package channel_page

import (
	"github.com/funtimecoding/soil/pkg/chat/discord/message"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/shorten"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func messageRow(m *message.Message) gomponents.Node {
	author := m.Raw.Author
	var reply gomponents.Node

	if r := m.Raw.ReferencedMessage; r != nil {
		reply = html.Div(
			html.Class(constant.MessageReplyClass),
			gomponents.Text(
				join.Empty(
					constant.ReplyMarker,
					r.Author.EffectiveName(),
					": ",
					shorten.Ellipsis(r.Content, constant.ReplyExcerpt),
				),
			),
		)
	}

	return html.Div(
		html.Class(constant.MessageClass),
		html.Img(
			html.Class(constant.AvatarClass),
			html.Src(stillAvatar(&author)),
			html.Alt(""),
		),
		html.Div(
			html.Class(constant.MessageHeadClass),
			gomponents.Text(author.EffectiveName()),
			html.Span(
				html.Class(constant.MessageTimeClass),
				gomponents.Text(time.FormatCompact(m.Create)),
			),
		),
		reply,
		html.Div(
			html.Class(constant.MessageTextClass),
			gomponents.Text(m.Content),
		),
	)
}
