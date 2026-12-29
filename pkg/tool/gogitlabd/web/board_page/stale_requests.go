package board_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"github.com/funtimecoding/soil/pkg/web/component/tile_grid"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"time"
)

func StaleRequests(
	entries []*request_entry.Entry,
	now time.Time,
) gomponents.Node {
	if len(entries) == 0 {
		return gomponents.Group(nil)
	}

	cards := make([]gomponents.Node, 0, len(entries))

	for _, e := range entries {
		cards = append(cards, staleCard(e, now))
	}

	return gomponents.Group(
		[]gomponents.Node{
			html.H3(gomponents.Text(constant.StaleTitle)),
			tile_grid.New(cards).Node(),
		},
	)
}
