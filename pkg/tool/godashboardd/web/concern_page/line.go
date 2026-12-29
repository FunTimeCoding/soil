package concern_page

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func line(c *concern.Concern) gomponents.Node {
	text := c.Reason

	if text == "" {
		text = c.Subject
	}

	if c.Link == "" {
		return html.Span(html.Title(c.Subject), gomponents.Text(text))
	}

	return html.A(
		html.Href(c.Link),
		html.Target("_blank"),
		html.Title(c.Subject),
		gomponents.Text(text),
	)
}
