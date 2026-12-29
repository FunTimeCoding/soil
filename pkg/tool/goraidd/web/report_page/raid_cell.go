package report_page

import (
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/component"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func raidCell(
	raids map[string]raid.Raid,
	name string,
) gomponents.Node {
	r, okay := raids[name]

	if !okay {
		return html.Td()
	}

	return html.Td(
		html.A(
			html.Href(component.RaidPath(r.Identifier)),
			gomponents.Text(r.Name),
		),
	)
}
