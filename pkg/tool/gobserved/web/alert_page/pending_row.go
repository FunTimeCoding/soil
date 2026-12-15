package alert_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func pendingRow(p *pending.Pending) gomponents.Node {
	return html.Tr(
		html.Td(gomponents.Text(p.Rule)),
		html.Td(gomponents.Text(Subtitle(p.Labels))),
		html.Td(
			badge.New(join.Empty("fires ~", time.FormatCompact(p.Fires))).
				Quiet().
				Node(),
		),
	)
}
