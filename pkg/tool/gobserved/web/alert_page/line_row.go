package alert_page

import (
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func lineRow(l *alert_log.Line) gomponents.Node {
	return html.Tr(
		html.Td(gomponents.Text(time.FormatCompact(l.Time))),
		html.Td(levelBadge(l.Level)),
		html.Td(html.Code(gomponents.Text(l.Text))),
	)
}
