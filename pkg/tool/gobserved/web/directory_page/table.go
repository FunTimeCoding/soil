package directory_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
)

func (p *Page) Table(t *target.Target) gomponents.Node {
	var rows []gomponents.Node

	for _, m := range t.Metrics {
		rows = append(rows, p.row(m))
	}

	return table.New(
		constant.MetricColumn,
		constant.TypeColumn,
		constant.HelpColumn,
		constant.UsersColumn,
	).Rows(rows).Node()
}
