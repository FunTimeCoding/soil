package channel_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) compose() gomponents.Node {
	return html.Div(
		html.Class(constant.ComposeClass),
		entry.New(
			MessagesPath(p.view.Guild, p.view.Channel.ID()),
			constant.SendLabel,
		).
			Text(constant.MessageField, "", "").
			Placeholder(join.Empty("Message #", p.view.Channel.Name())).
			Required().
			Swap(constant.MessageListTarget, webConstant.SwapOuter).
			ResetAfter().
			Inline().
			Node(),
	)
}
