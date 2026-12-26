package permission_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/permission_report"
	"maragu.dev/gomponents"
)

func Closed(w *permission_report.Row) gomponents.Node {
	return opening(w).Response()
}
