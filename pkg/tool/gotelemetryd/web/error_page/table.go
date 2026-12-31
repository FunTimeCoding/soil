package error_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"strconv"
)

func Table(issues []*error_issue.Issue) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(issues))

	for _, i := range issues {
		rows = append(
			rows,
			html.Tr(
				html.Td(
					html.A(
						html.Href(path(i.Identifier)),
						gomponents.Text(i.Title),
					),
				),
				html.Td(gomponents.Text(i.Service)),
				html.Td(gomponents.Text(strconv.FormatInt(i.Count, 10))),
				layout.TimeCell(i.FirstTime),
				layout.TimeCell(i.LastTime),
			),
		)
	}

	return table.New("Error", "Service", "Count", "First", "Last").
		Numeric(2).
		Rows(rows).
		Empty("No open errors.").
		Node()
}
