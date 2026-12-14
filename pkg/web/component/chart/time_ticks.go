package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func (c *Chart) timeTicks() []gomponents.Node {
	if c.end.Sub(c.start) > constant.ChartHourSpan {
		return c.dayTicks()
	}

	return c.hourTicks()
}
