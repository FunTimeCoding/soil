package strip

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/time_tick"
	"maragu.dev/gomponents"
)

func (s *Strip) tickNodes() []gomponents.Node {
	var result []gomponents.Node

	for _, t := range time_tick.Ticks(s.start, s.end) {
		x := fmt.Sprintf("%.1f", s.horizontal(t.Time))
		result = append(
			result,
			gomponents.El(
				"line",
				gomponents.Attr("x1", x),
				gomponents.Attr(
					"y1",
					fmt.Sprintf(
						"%.1f",
						constant.StripBarTop+constant.StripBarHeight,
					),
				),
				gomponents.Attr("x2", x),
				gomponents.Attr(
					"y2",
					fmt.Sprintf(
						"%.1f",
						constant.StripBarTop+
							constant.StripBarHeight+
							constant.StripTickLength,
					),
				),
				gomponents.Attr("class", "strip-grid"),
			),
			gomponents.El(
				constant.TextElement,
				gomponents.Attr("x", x),
				gomponents.Attr(
					"y",
					fmt.Sprintf("%.1f", constant.StripLabelTop),
				),
				gomponents.Attr("class", "strip-label"),
				gomponents.Text(t.Label),
			),
		)
	}

	return result
}
