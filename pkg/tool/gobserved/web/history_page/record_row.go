package history_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func recordRow(
	r record.Record,
	window string,
	now time.Time,
) gomponents.Node {
	end := now

	if r.End != nil {
		end = *r.End
	}

	return html.Tr(
		html.Td(gomponents.Text(soilTime.FormatCompact(r.Start))),
		html.Td(gomponents.Text(soilTime.FormatSpan(end.Sub(r.Start)))),
		html.Td(
			html.A(
				html.Href(Path(constant.HistoryPath, window, r.Name)),
				gomponents.Text(r.Name),
			),
		),
		html.Td(gomponents.Text(r.Instance)),
		html.Td(gomponents.Text(alert_page.Subtitle(r.Labels))),
		html.Td(
			gomponents.If(
				r.End == nil,
				badge.New(prometheusConstant.FiringState).
					Color(alert_page.Accent(r.Severity)).
					Node(),
			),
		),
	)
}
