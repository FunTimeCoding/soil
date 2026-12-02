package backup_page

import (
	"fmt"
	"github.com/dustin/go-humanize"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func backupRow(
	b *backup.Backup,
	targets []*restore_target.Target,
) gomponents.Node {
	var actions []gomponents.Node

	for _, t := range targets {
		actions = append(
			actions,
			swapped(constant.BackupRestorePath, t.Label, b.Instance).
				Hidden(constant.BackupField, b.Name).
				Hidden(constant.TargetField, t.Key).
				Confirm(fmt.Sprintf(t.Confirm, b.Instance, b.Name)).
				Node(),
		)
	}

	actions = append(
		actions,
		swapped(
			constant.BackupDeletePath,
			constant.BackupDeleteLabel,
			b.Instance,
		).
			Hidden(constant.BackupField, b.Name).
			Confirm(fmt.Sprintf(constant.BackupDeleteAsk, b.Name, b.Instance)).
			Node(),
	)

	return html.Tr(
		layout.TimeCell(b.Time),
		html.Td(gomponents.Text(humanize.Bytes(uint64(b.Size)))),
		html.Td(
			html.Div(
				html.Class(webConstant.ActionRowClass),
				gomponents.Group(actions),
			),
		),
	)
}
