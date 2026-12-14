package alert_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"github.com/funtimecoding/soil/pkg/web/component/chart"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func chartFigure(c *alert_chart.Chart) gomponents.Node {
	heading := html.P(
		html.Code(
			gomponents.Text(
				join.Space(
					c.Comparison.Left,
					c.Comparison.Operator,
					c.Comparison.Right,
				),
			),
		),
	)

	if len(c.Left) == 0 {
		return html.Div(heading, absent(constant.ChartWindowEmpty))
	}

	all := chartSeries(c)
	lowest, highest := chartBounds(all)

	return html.Div(
		heading,
		chart.New(c.Start, c.End).
			WithRange(lowest, highest).
			WithFormat(compact).
			WithSeries(all...).
			Node(),
	)
}
