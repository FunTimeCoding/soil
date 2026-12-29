package concern_board

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	"slices"
)

func (b *Board) Complete() bool {
	return b.Read && b.Reason == "" && !slices.ContainsFunc(
		b.Cards,
		func(c *concern_card.Card) bool { return c.Reason != "" },
	)
}
