package concern_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	"github.com/funtimecoding/soil/pkg/web/component/badge"
	"github.com/funtimecoding/soil/pkg/web/component/card"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"strconv"
	"time"
)

func concernCard(
	c *concern_card.Card,
	now time.Time,
) gomponents.Node {
	result := card.New(Title(c)).
		Identifier(join.Dash([]string{"concern", c.Service, c.Kind})).
		Task().
		Accent(accent(c))

	if c.Kind != "" {
		result.Subtitle(c.Service)
	}

	if len(c.Concerns) > 0 {
		result.State(
			badge.Row(
				badge.New(strconv.Itoa(len(c.Concerns))).
					Color(webConstant.WarnColor).
					Node(),
			),
			list(c, now),
		)
	}

	if c.Reason != "" {
		result.State(
			html.P(
				html.Class(constant.ConcernReasonClass),
				gomponents.Text(c.Reason),
			),
		)
	}

	return result.Node()
}
