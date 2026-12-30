package authority_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func RequestTable(requests []authority_request.Request) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(requests))

	for _, r := range requests {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(r.Name)),
				html.Td(gomponents.Text(r.CommonName)),
				html.Td(gomponents.Text(requested(&r))),
				layout.TimeCell(r.Created),
			),
		)
	}

	return gomponents.If(
		len(requests) > 0,
		gomponents.Group{
			html.H2(gomponents.Text("Waiting for the root's signature")),
			table.New("Name", "Common name", "Permits", "Requested").
				Rows(rows).
				Node(),
		},
	)
}
