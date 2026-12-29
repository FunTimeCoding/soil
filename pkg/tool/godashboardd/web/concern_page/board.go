package concern_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"github.com/funtimecoding/soil/pkg/web/component"
	"github.com/funtimecoding/soil/pkg/web/component/tile_grid"
	"maragu.dev/gomponents"
	"time"
)

func Board(
	b *concern_board.Board,
	now time.Time,
) gomponents.Node {
	var nodes []gomponents.Node

	if b.Reason != "" {
		nodes = append(
			nodes,
			component.Alert(fmt.Sprintf(constant.UnreadFormat, b.Reason)),
		)
	}

	if !b.Read {
		return gomponents.Group(append(nodes, absent(constant.ConcernPending)))
	}

	if len(b.Cards) == 0 {
		if b.Reason == "" {
			nodes = append(nodes, absent(constant.ConcernNothing))
		}

		return gomponents.Group(nodes)
	}

	cards := make([]gomponents.Node, 0, len(b.Cards))

	for _, c := range b.Cards {
		cards = append(cards, concernCard(c, now))
	}

	return gomponents.Group(append(nodes, tile_grid.New(cards).Node()))
}
