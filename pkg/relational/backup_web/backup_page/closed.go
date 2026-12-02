package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
	"maragu.dev/gomponents"
)

func Closed(s *backup_summary.Summary) gomponents.Node {
	return opening(s).Response()
}
