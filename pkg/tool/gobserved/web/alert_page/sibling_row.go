package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func siblingRow(a *alert.Alert) gomponents.Node {
	return html.Tr(
		html.Td(
			html.A(
				html.Href(DetailPath(a.Fingerprint)),
				gomponents.Text(Subtitle(a.Labels)),
			),
		),
		html.Td(gomponents.Text(a.State)),
	)
}
