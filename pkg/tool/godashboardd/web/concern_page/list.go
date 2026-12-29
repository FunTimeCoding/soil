package concern_page

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func list(
	c *concern_card.Card,
	now time.Time,
) gomponents.Node {
	shown := c.Concerns[:min(len(c.Concerns), constant.MaximumCardConcerns)]
	items := make([]gomponents.Node, 0, len(shown)+1)

	for _, v := range shown {
		items = append(items, html.Li(line(v), age(v, now)))
	}

	if more := len(c.Concerns) - len(shown); more > 0 {
		items = append(items, html.Li(remainder(more, c.Page)))
	}

	return html.Ul(
		html.Class(constant.ConcernListClass),
		gomponents.Group(items),
	)
}
