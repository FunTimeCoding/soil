package alert_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/web/component/tile_grid"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func Folded(
	o *overview.Overview,
	now time.Time,
) gomponents.Node {
	var cards []gomponents.Node

	for _, a := range o.Alerts {
		if a.Suppressed() {
			cards = append(cards, alertCard(a, now))
		}
	}

	if len(cards) == 0 {
		return html.Div()
	}

	return html.Details(
		html.Summary(
			gomponents.Text(fmt.Sprintf("%d silenced or inhibited", len(cards))),
		),
		tile_grid.New(cards).Node(),
	)
}
