package concern_board

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	"slices"
)

func (b *Board) Sort() {
	slices.SortFunc(
		b.Cards,
		func(
			a *concern_card.Card,
			c *concern_card.Card,
		) int {
			if waits := len(a.Concerns) > 0; waits != (len(c.Concerns) > 0) {
				if waits {
					return -1
				}

				return 1
			}

			return cmp.Or(
				cmp.Compare(a.Service, c.Service),
				cmp.Compare(a.Kind, c.Kind),
			)
		},
	)
}
