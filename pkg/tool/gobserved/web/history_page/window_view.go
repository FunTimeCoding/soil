package history_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func WindowView(
	t []top.Record,
	v []record.Record,
	window string,
	now time.Time,
) gomponents.Node {
	return html.Div(
		html.Section(
			html.H4(gomponents.Text(constant.HistoryRulesTitle)),
			tops(t, window),
		),
		html.Section(
			html.H4(gomponents.Text(constant.HistoryFiredTitle)),
			records(v, window, constant.HistoryWindowQuiet, now),
		),
	)
}
