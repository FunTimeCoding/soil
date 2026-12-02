package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"github.com/funtimecoding/soil/pkg/time"
)

func newest(s *backup_summary.Summary) string {
	if len(s.Backups) == 0 {
		return constant.BackupsNone
	}

	return time.Relative(s.Backups[0].Time)
}
