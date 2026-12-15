package history_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func tops(
	v []top.Record,
	window string,
) gomponents.Node {
	var rows []gomponents.Node

	for _, r := range v {
		rows = append(
			rows,
			html.Tr(
				html.Td(
					html.A(
						html.Href(Path(constant.HistoryPath, window, r.Name)),
						gomponents.Text(r.Name),
					),
				),
				html.Td(gomponents.Text(fmt.Sprint(r.Count))),
				html.Td(gomponents.Text(time.FormatSpan(r.AverageDuration))),
				html.Td(gomponents.Text(fmt.Sprint(r.CurrentlyFiring))),
			),
		)
	}

	return table.New("Alert", "Count", "Average", "Firing now").
		Numeric(1, 3).
		Rows(rows).
		Empty(constant.HistoryWindowQuiet).
		Node()
}
