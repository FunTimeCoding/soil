package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Region(
	summaries []*backup_summary.Summary,
	open string,
	targets []*restore_target.Target,
	alert string,
) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(summaries))

	for _, s := range summaries {
		o := opening(s)

		if s.Instance == open {
			o.Detail(constant.BackupColumns, content(s, targets)...)
		}

		rows = append(rows, o.Node())
	}

	return html.Div(
		html.ID(constant.BackupsMark),
		gomponents.If(alert != "", layout.Alert(alert)),
		table.New("Instance", "Size", constant.BackupsTitle, "Newest").
			Rows(rows).
			Empty(constant.InstancesEmpty).
			Node(),
	)
}
