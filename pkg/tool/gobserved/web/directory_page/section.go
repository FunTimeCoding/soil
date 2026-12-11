package directory_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (p *Page) section(
	title string,
	v []*target.Target,
	open bool,
) gomponents.Node {
	if len(v) == 0 {
		return nil
	}

	var targets []gomponents.Node

	for _, t := range v {
		targets = append(targets, p.target(t))
	}

	return html.Details(
		gomponents.If(open, html.Open()),
		html.Summary(
			html.Strong(gomponents.Text(title)),
			gomponents.Text(fmt.Sprintf(" · %d targets", len(v))),
		),
		gomponents.Group(targets),
	)
}
