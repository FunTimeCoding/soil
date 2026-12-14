package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"time"
)

func (c *Chart) hourTicks() []gomponents.Node {
	step := int(hourInterval(c.end.Sub(c.start)) / time.Hour)
	at := c.start.Truncate(time.Hour)

	if !at.After(c.start) {
		at = at.Add(time.Hour)
	}

	var nodes []gomponents.Node

	for ; at.Before(c.end); at = at.Add(time.Hour) {
		if at.Hour()%step != 0 {
			continue
		}

		nodes = append(
			nodes,
			c.tick(at, at.Format(constant.ChartHourLayout))...)
	}

	return nodes
}
