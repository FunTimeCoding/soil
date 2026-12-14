package strip

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func (s *Strip) Node() gomponents.Node {
	nodes := []gomponents.Node{
		gomponents.El(
			"rect",
			gomponents.Attr("x", fmt.Sprintf("%.1f", constant.StripMargin)),
			gomponents.Attr("y", fmt.Sprintf("%.1f", constant.StripBarTop)),
			gomponents.Attr(
				"width",
				fmt.Sprintf(
					"%.1f",
					constant.StripViewWidth-2*constant.StripMargin,
				),
			),
			gomponents.Attr(
				"height",
				fmt.Sprintf("%.1f", constant.StripBarHeight),
			),
			gomponents.Attr("class", "strip-track"),
		),
	}

	for _, v := range s.spans {
		nodes = append(nodes, s.spanNode(v))
	}

	nodes = append(nodes, s.tickNodes()...)

	return html.Div(
		html.Class("strip"),
		html.SVG(
			gomponents.Attr(
				"viewBox",
				fmt.Sprintf(
					"0 0 %.0f %.0f",
					constant.StripViewWidth,
					constant.StripViewHeight,
				),
			),
			gomponents.Group(nodes),
		),
	)
}
