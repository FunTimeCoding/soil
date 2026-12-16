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
	place bool,
	empty string,
) gomponents.Node {
	columns := []string{
		constant.CallerHeader,
		constant.PeerHeader,
		constant.HostHeader,
	}

	if place {
		columns = append(columns, constant.PlaceHeader)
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
								constant.PlacementsPath,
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
				html.Td(html.Small(gomponents.Text(d.Host))),
				gomponents.If(place, PlaceCell(d.PlaceKind, d.PlaceName)),
				html.Td(
					gomponents.If(
						d.Resting,
						html.Small(gomponents.Text(constant.RestingValue)),
					),
				),
				layout.TimeCell(d.SeenAt),
			),
		)
	}

	return table.New(columns...).Rows(rows).Empty(empty).Node()
}
