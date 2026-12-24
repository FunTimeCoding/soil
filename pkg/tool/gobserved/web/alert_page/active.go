package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/web/component"
	"github.com/funtimecoding/soil/pkg/web/component/tile_grid"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func Active(
	o *overview.Overview,
	now time.Time,
) gomponents.Node {
	if !o.Read {
		return absent(constant.FirstReadPending)
	}

	var nodes []gomponents.Node

	for _, i := range o.UnreachableInstances {
		nodes = append(
			nodes,
			component.Alert(
				fmt.Sprintf("Alertmanager of %s is unreachable.", i),
			),
		)
	}

	var cards []gomponents.Node

	for _, a := range o.Alerts {
		if !a.Suppressed() {
			cards = append(cards, alertCard(a, now))
		}
	}

	if len(cards) == 0 {
		if len(o.UnreachableInstances) == 0 {
			nodes = append(nodes, absent(constant.NothingFiring))
		}

		return html.Div(nodes...)
	}

	return html.Div(append(nodes, tile_grid.New(cards).Node())...)
}
