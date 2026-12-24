package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/web/component"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Pending(o *overview.Overview) gomponents.Node {
	var nodes []gomponents.Node

	for _, i := range o.UnreachableRuleInstances {
		nodes = append(
			nodes,
			component.Alert(fmt.Sprintf("Prometheus of %s is unreachable.", i)),
		)
	}

	if len(o.Pending) == 0 {
		return html.Div(nodes...)
	}

	var rows []gomponents.Node

	for _, p := range o.Pending {
		rows = append(rows, pendingRow(p))
	}

	return html.Div(
		append(
			nodes,
			html.Details(
				html.Open(),
				html.Summary(
					gomponents.Text(fmt.Sprintf("%d pending", len(o.Pending))),
				),
				table.New().Headerless().Rows(rows).Node(),
			),
		)...,
	)
}
