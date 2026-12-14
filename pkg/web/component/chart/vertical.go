package chart

import "github.com/funtimecoding/soil/pkg/web/constant"

func (c *Chart) vertical(value float64) float64 {
	height := constant.ChartViewHeight -
		constant.ChartMarginTop -
		constant.ChartMarginBottom
	lower := c.lower()
	extent := c.upper() - lower

	if extent <= 0 {
		extent = 1
	}

	return constant.ChartViewHeight -
		constant.ChartMarginBottom -
		(value-lower)*height/extent
}
