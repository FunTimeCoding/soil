package permission_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/permission_report"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func row(w *permission_report.Row) gomponents.Node {
	if len(w.Commands) == 0 {
		return html.Tr(gomponents.Group(cells(w)))
	}

	return opening(w).Node()
}
