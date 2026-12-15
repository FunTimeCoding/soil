package history_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"time"
)

func records(
	v []record.Record,
	window string,
	empty string,
	now time.Time,
) gomponents.Node {
	var rows []gomponents.Node

	for _, r := range newest(v) {
		rows = append(rows, recordRow(r, window, now))
	}

	return table.New(
		"Started",
		"Length",
		"Alert",
		constant.InstanceColumn,
		"Target",
		"",
	).
		Rows(rows).
		Empty(empty).
		Node()
}
