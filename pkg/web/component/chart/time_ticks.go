package chart

import (
	"github.com/funtimecoding/soil/pkg/web/time_tick"
	"maragu.dev/gomponents"
)

func (c *Chart) timeTicks() []gomponents.Node {
	var result []gomponents.Node

	for _, t := range time_tick.Ticks(c.start, c.end) {
		result = append(result, c.tick(t.Time, t.Label)...)
	}

	return result
}
