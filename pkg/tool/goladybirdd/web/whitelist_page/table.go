package whitelist_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Table(entries []*whitelist_entry.Entry) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(entries))

	for _, v := range entries {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(v.Domain)),
				layout.TimeCell(v.CreateTime),
				html.Td(
					action.New(constant.ReleasePath, "Remove").
						Hidden(constant.DomainField, v.Domain).
						Confirm(
							fmt.Sprintf("Stop keeping cookies of %s?", v.Domain),
						).
						Small().
						Node(),
				),
			),
		)
	}

	return table.New("Domain", "Added", "").
		Rows(rows).
		Empty("No domain kept yet - every cookie goes at the next start.").
		Node()
}
