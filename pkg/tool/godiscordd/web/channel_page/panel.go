package channel_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) panel() gomponents.Node {
	if p.view.Channel == nil {
		return html.Section(
			html.Class(constant.PanelClass),
			html.P(
				html.Class(constant.PlaceholderClass),
				gomponents.Text(constant.ChannelPlaceholder),
			),
		)
	}

	return html.Section(
		html.Class(constant.PanelClass),
		html.Header(
			html.Class(constant.PanelHeaderClass),
			gomponents.Text(join.Empty("# ", p.view.Channel.Name())),
		),
		MessageList(p.view.Messages),
		p.compose(),
	)
}
