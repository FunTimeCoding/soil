package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
)

func content(
	s *backup_summary.Summary,
	targets []*restore_target.Target,
) []gomponents.Node {
	rows := make([]gomponents.Node, 0, len(s.Backups))

	for _, b := range s.Backups {
		rows = append(rows, backupRow(b, targets))
	}

	return []gomponents.Node{
		swapped(
			constant.BackupCreatePath,
			constant.BackupNowLabel,
			s.Instance,
		).Node(),
		table.New("Taken", "Size", "").
			Rows(rows).
			Empty(constant.BackupsEmpty).
			Node(),
	}
}
