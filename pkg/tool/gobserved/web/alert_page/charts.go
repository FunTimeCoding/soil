package alert_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"maragu.dev/gomponents"
)

func Charts(charts []*alert_chart.Chart) gomponents.Node {
	if len(charts) == 0 {
		return absent(constant.ChartMissingSeries)
	}

	var nodes []gomponents.Node

	for _, c := range charts {
		nodes = append(nodes, chartFigure(c))
	}

	return gomponents.Group(nodes)
}
