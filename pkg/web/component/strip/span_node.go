package strip

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/component/strip/span"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func (s *Strip) spanNode(v *span.Span) gomponents.Node {
	left := s.horizontal(v.Start)
	width := max(s.horizontal(v.End)-left, constant.StripSpanMinimum)

	return gomponents.El(
		"rect",
		gomponents.Attr("x", fmt.Sprintf("%.1f", left)),
		gomponents.Attr("y", fmt.Sprintf("%.1f", constant.StripBarTop)),
		gomponents.Attr("width", fmt.Sprintf("%.1f", width)),
		gomponents.Attr("height", fmt.Sprintf("%.1f", constant.StripBarHeight)),
		gomponents.If(v.Color == "", gomponents.Attr("class", "strip-span")),
		gomponents.If(
			v.Color != "",
			gomponents.Attr("class", "strip-span strip-span-accent"),
		),
		gomponents.If(
			v.Color != "",
			gomponents.Attr("style", fmt.Sprintf("fill: %s", v.Color)),
		),
		gomponents.El("title", gomponents.Text(v.Title)),
	)
}
