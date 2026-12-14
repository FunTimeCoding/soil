package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"time"
)

func (c *Chart) dayTicks() []gomponents.Node {
	var nodes []gomponents.Node
	day := time.Date(
		c.start.Year(),
		c.start.Month(),
		c.start.Day(),
		0,
		0,
		0,
		0,
		c.start.Location(),
	).AddDate(0, 0, 1)

	for ; day.Before(c.end); day = day.AddDate(0, 0, 1) {
		nodes = append(
			nodes,
			c.tick(day, day.Format(constant.ChartDayLayout))...)
	}

	return nodes
}
