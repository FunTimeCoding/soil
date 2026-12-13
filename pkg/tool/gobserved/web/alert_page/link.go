package alert_page

import (
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func link(
	locator string,
	label string,
) gomponents.Node {
	return html.A(
		html.Href(locator),
		gomponents.Text(label),
		gomponents.Text(" "),
	)
}
