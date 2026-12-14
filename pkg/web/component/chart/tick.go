package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"time"
)

func (c *Chart) tick(
	at time.Time,
	label string,
) []gomponents.Node {
	x := c.horizontal(at)

	return []gomponents.Node{
		svgLine(
			x,
			constant.ChartMarginTop,
			x,
			constant.ChartViewHeight-constant.ChartMarginBottom,
			"chart-grid",
		),
		svgText(
			x,
			constant.ChartViewHeight-constant.ChartMarginBottom+16,
			"chart-label chart-label-time",
			label,
		),
	}
}
