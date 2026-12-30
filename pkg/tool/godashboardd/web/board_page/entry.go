package board_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/dashboard_entry"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func entry(v *dashboard_entry.Entry) gomponents.Node {
	return html.Div(
		html.A(
			html.Href(v.Link),
			html.Target("_blank"),
			html.Class("board-entry-link"),
			gomponents.Attr(constant.LabelAttribute, v.Label),
			html.Img(
				html.Src(iconLink(v.Icon)),
				html.Class("board-icon"),
				html.Alt(v.Label),
				html.Loading("lazy"),
			),
			html.Span(gomponents.Text(v.Label)),
		),
	)
}
