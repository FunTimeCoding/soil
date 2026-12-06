package server

import (
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func hiddenInput(
	name string,
	value string,
) gomponents.Node {
	return html.Input(html.Type("hidden"), html.Name(name), html.Value(value))
}
