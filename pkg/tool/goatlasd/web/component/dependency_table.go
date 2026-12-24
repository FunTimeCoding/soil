package component

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/url"
)

func DependencyTable(
	v []*dependency.Dependency,
	hostColumn bool,
	empty string,
) gomponents.Node {
	columns := []string{
		constant.CallerHeader,
		constant.PeerHeader,
		constant.TargetHeader,
	}

	if hostColumn {
		columns = append(columns, constant.HostHeader)
	}

	columns = append(columns, constant.StateHeader, constant.SeenHeader)
	rows := make([]gomponents.Node, 0, len(v))

	for _, d := range v {
		rows = append(
			rows,
			html.Tr(
				html.Td(
					html.A(
						html.Href(
							join.Empty(
								constant.WorkloadsPath,
								"?",
								url.Values{
									constant.SearchParameter: {d.Job},
								}.Encode(),
							),
						),
						gomponents.Text(d.Job),
					),
				),
				html.Td(gomponents.Text(d.Peer)),
				html.Td(html.Small(gomponents.Text(d.Target))),
				gomponents.If(hostColumn, HostCell(d.HostKind, d.HostName)),
				html.Td(
					gomponents.If(
						d.Resting,
						html.Small(gomponents.Text(constant.RestingValue)),
					),
				),
				layout.TimeCell(d.ObserveTime),
			),
		)
	}

	return table.New(columns...).Rows(rows).Empty(empty).Node()
}
