package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"math"
)

func (c *Chart) grid() []gomponents.Node {
	var nodes []gomponents.Node
	lower := c.lower()
	s := c.step()
	lines := int(math.Round((c.upper() - lower) / s))

	for i := 0; i <= lines; i++ {
		value := lower + float64(i)*s
		y := c.vertical(value)
		class := "chart-grid"

		if i == lines {
			class = "chart-ceiling"
		}

		nodes = append(
			nodes,
			svgLine(
				constant.ChartMarginLeft,
				y,
				constant.ChartViewWidth-constant.ChartMarginRight,
				y,
				class,
			),
			svgText(
				constant.ChartMarginLeft-6,
				y+3,
				"chart-label chart-label-value",
				c.format(value),
			),
		)
	}

	return nodes
}
