package backup_page

import (
	"github.com/dustin/go-humanize"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/component/opening_row"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func opening(s *backup_summary.Summary) *opening_row.OpeningRow {
	return opening_row.New(
		join.Empty(constant.BackupRowPrefix, s.Instance),
		fragment(constant.BackupOpenPath, s.Instance),
		fragment(constant.BackupShutPath, s.Instance),
	).Cells(
		html.Td(gomponents.Text(s.Instance)),
		html.Td(gomponents.Text(humanize.Bytes(uint64(s.Size)))),
		html.Td(gomponents.Text(count(len(s.Backups)))),
		html.Td(gomponents.Text(newest(s))),
	)
}
