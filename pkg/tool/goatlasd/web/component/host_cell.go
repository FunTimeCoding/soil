package component

import (
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func HostCell(
	kind string,
	name string,
) gomponents.Node {
	if name == "" {
		return html.Td()
	}

	return html.Td(
		html.A(html.Href(HostLocator(kind, name)), gomponents.Text(name)),
	)
}
