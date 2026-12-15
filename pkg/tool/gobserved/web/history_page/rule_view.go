package history_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/strings/join"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/component/strip"
	"github.com/funtimecoding/soil/pkg/web/component/strip/span"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func RuleView(
	v []record.Record,
	window string,
	start time.Time,
	now time.Time,
) gomponents.Node {
	s := strip.New(start, now)

	for _, r := range v {
		end := now

		if r.End != nil {
			end = *r.End
		}

		s.WithSpans(
			span.New(
				r.Start,
				end,
				join.Empty(
					alert_page.Subtitle(r.Labels),
					" · ",
					soilTime.FormatCompact(r.Start),
				),
			).Accent(alert_page.Accent(r.Severity)),
		)
	}

	return html.Div(
		s.Node(),
		records(v, window, constant.HistoryRuleQuiet, now),
	)
}
