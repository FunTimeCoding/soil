package channel_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) Node() gomponents.Node {
	return html.Div(
		html.Class(constant.LayoutClass),
		p.rail(),
		p.channelList(),
		p.panel(),
	)
}
