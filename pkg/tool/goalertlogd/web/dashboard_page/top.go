package dashboard_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web/alert_page"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web/component"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Top(records []top.Record) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(records))

	for _, r := range records {
		rows = append(
			rows,
			html.Tr(
				html.Td(
					html.A(
						html.Href(alert_page.Path(r.Name)),
						gomponents.Text(r.Name),
					),
				),
				html.Td(gomponents.Textf("%d", r.Count)),
				html.Td(gomponents.Text(time.FormatSpan(r.AverageDuration))),
				html.Td(gomponents.Textf("%d", r.CurrentlyFiring)),
				html.Td(component.SeverityBadge(r.Severity)),
			),
		)
	}

	return table.New("Name", "Count", "Avg Duration", "Firing", "Severity").
		Numeric(1, 3).
		Rows(rows).
		Empty("No alerts in the last 7 days.").
		Node()
}
