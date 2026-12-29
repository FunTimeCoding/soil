package concern_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func age(
	c *concern.Concern,
	now time.Time,
) gomponents.Node {
	if c.StartTime.IsZero() {
		return nil
	}

	text := constant.ConcernToday

	if days := int(now.Sub(c.StartTime).Hours()) / 24; days > 0 {
		text = fmt.Sprintf(constant.ConcernDayFormat, days)
	}

	return html.Span(
		html.Class(constant.ConcernAgeClass),
		gomponents.Text(text),
	)
}
