package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"maragu.dev/gomponents"
)

func Detail(
	s *backup_summary.Summary,
	targets []*restore_target.Target,
) gomponents.Node {
	return opening(s).
		Detail(constant.BackupColumns, content(s, targets)...).
		Response()
}
