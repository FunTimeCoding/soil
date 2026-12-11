package directory_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	"github.com/funtimecoding/soil/pkg/web/component/highlight"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) target(t *target.Target) gomponents.Node {
	var rows []gomponents.Node

	for _, m := range t.Metrics {
		rows = append(rows, p.row(m))
	}

	var namespace gomponents.Node

	if t.Namespace != "" {
		namespace = gomponents.Group{
			gomponents.Text(" "),
			html.Small(highlight.New(t.Namespace, p.terms...).Node()),
		}
	}

	return html.Details(
		html.Class(constant.DirectoryTargetClass),
		gomponents.If(p.query != "", html.Open()),
		html.Summary(
			html.Strong(highlight.New(t.Job, p.terms...).Node()),
			namespace,
			html.Span(
				html.Class(constant.DirectoryCountClass),
				gomponents.Text(
					fmt.Sprintf(
						" %d metrics · %d used",
						len(t.Metrics),
						t.Used(),
					),
				),
			),
			gomponents.If(t.Own, chip.New(constant.OwnChip).Node()),
			gomponents.If(t.Favourite, chip.New(constant.FavouriteChip).Node()),
		),
		table.New(
			constant.MetricColumn,
			constant.TypeColumn,
			constant.HelpColumn,
			constant.UsersColumn,
		).Rows(rows).Node(),
	)
}
