package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func eventRow(e *alert_log.Event) gomponents.Node {
	return html.Tr(
		html.Td(gomponents.Text(time.FormatCompact(e.Time))),
		html.Td(levelBadge(e.Severity)),
		html.Td(html.Strong(gomponents.Text(e.Reason))),
		html.Td(
			gomponents.Text(e.Text),
			gomponents.If(
				e.Count > 1,
				html.Small(gomponents.Text(fmt.Sprintf(" ×%d", e.Count))),
			),
		),
	)
}
