package alert_page

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func episodeRow(
	e *alert_history.Episode,
	severity string,
) gomponents.Node {
	return html.Tr(
		html.Td(gomponents.Text(time.FormatCompact(e.Start))),
		html.Td(gomponents.Text(time.FormatSpan(e.End.Sub(e.Start)))),
		html.Td(gomponents.Text(Subtitle(e.Labels))),
		html.Td(
			gomponents.If(
				e.Own,
				badge.New(constant.HistoryOwnLabel).Color(Accent(severity)).Node(),
			),
			gomponents.If(
				e.Firing,
				badge.New(prometheusConstant.FiringState).Quiet().Node(),
			),
		),
	)
}
