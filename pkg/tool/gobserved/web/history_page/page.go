package history_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Page(
	window string,
	name string,
) gomponents.Node {
	var head gomponents.Node

	if name == "" {
		var chips []gomponents.Node

		for _, w := range constant.HistoryWindows {
			c := chip.New(w).Link(Path(constant.HistoryPath, w, ""))

			if w == window {
				c.Current()
			}

			chips = append(chips, c.Node())
		}

		head = html.Div(
			html.Class(webConstant.ClusterClass),
			gomponents.Group(chips),
		)
	} else {
		head = html.Div(
			html.Class(webConstant.ClusterClass),
			chip.New(constant.HistoryBackLabel).
				Link(Path(constant.HistoryPath, window, "")).
				Node(),
			html.Strong(gomponents.Text(name)),
		)
	}

	return gomponents.Group(
		[]gomponents.Node{
			head,
			html.Div(
				extended.Get(Path(constant.HistoryRegionPath, window, name)),
				extended.Trigger(constant.HistoryRefresh),
				extended.Swap(webConstant.SwapInner),
			),
		},
	)
}
