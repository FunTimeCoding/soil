package permission_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/permission_report"
	"maragu.dev/gomponents"
)

func Detail(w *permission_report.Row) gomponents.Node {
	return opening(w).Detail(len(cells(w)), commands(w)).Response()
}
