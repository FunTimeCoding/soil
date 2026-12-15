package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"github.com/funtimecoding/soil/pkg/web/component/strip"
	"github.com/funtimecoding/soil/pkg/web/component/strip/span"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func History(h *alert_history.History) gomponents.Node {
	title := html.H4(gomponents.Text(constant.HistoryTitle))

	if len(h.Episodes) == 0 {
		return html.Section(title, absent(constant.HistoryQuiet))
	}

	s := strip.New(h.Start, h.End)
	var rows []gomponents.Node

	for i, e := range h.Episodes {
		v := span.New(e.Start, e.End, episodeTitle(e))

		if e.Own {
			v.Accent(Accent(h.Severity))
		}

		s.WithSpans(v)

		if i < constant.HistoryEpisodeCap {
			rows = append(rows, episodeRow(e, h.Severity))
		}
	}

	return html.Section(
		title,
		s.Node(),
		table.New().Headerless().Rows(rows).Node(),
	)
}
