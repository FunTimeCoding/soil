package directory_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) unresolved() gomponents.Node {
	v := p.directory.Unresolved

	if len(v) == 0 {
		return nil
	}

	var rows []gomponents.Node

	for _, u := range v {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(u.Instance)),
				html.Td(gomponents.Text(u.Dashboard)),
				html.Td(gomponents.Text(u.Panel)),
				layout.ClampCell(u.Reason),
			),
		)
	}

	return html.Details(
		html.Summary(
			html.Strong(gomponents.Text(constant.UnresolvedTitle)),
			gomponents.Text(fmt.Sprintf(" · %d", len(v))),
		),
		table.New(
			constant.InstanceColumn,
			constant.DashboardColumn,
			constant.PanelColumn,
			constant.ReasonColumn,
		).Rows(rows).Node(),
	)
}
