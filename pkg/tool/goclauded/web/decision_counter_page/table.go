package decision_counter_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_statistic"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Table(statistics []*decision_statistic.Statistic) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(statistics))

	for _, v := range statistics {
		cells := []gomponents.Node{html.Td(gomponents.Text(v.Session))}

		for _, n := range []int{
			v.Emitted,
			v.Decided,
			v.Bypassed,
			v.Defaulted,
			v.Declined,
			v.Irrelevant,
			v.Postponed,
			v.Abandoned,
			v.Bumped,
			v.Turns,
		} {
			cells = append(cells, html.Td(gomponents.Textf("%d", n)))
		}

		rows = append(rows, html.Tr(cells...))
	}

	return table.New(
		"Session",
		"Emitted",
		"Decided",
		"In chat",
		"Defaulted",
		"Declined",
		"Irrelevant",
		"Postponed",
		"Abandoned",
		"Bumped",
		"Turns",
	).
		Numeric(1, 2, 3, 4, 5, 6, 7, 8, 9, 10).
		Rows(rows).
		Empty("Nothing counted yet.").
		Node()
}
