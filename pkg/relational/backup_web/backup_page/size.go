package backup_page

import (
	"github.com/dustin/go-humanize"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
)

func size(s *backup_summary.Summary) string {
	if s.Failure != "" {
		return s.Failure
	}

	return humanize.Bytes(uint64(s.Size))
}
