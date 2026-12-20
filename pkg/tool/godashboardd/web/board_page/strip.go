package board_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/dashboard_entry"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) strip(v *dashboard_entry.Entry) gomponents.Node {
	rows := p.Rows(v)

	if rows == nil {
		return nil
	}

	return html.Div(
		html.Class("board-rows"),
		extended.StreamSwap(EventName(v.Label)),
		rows,
	)
}
