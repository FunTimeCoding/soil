package concern_board

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"

func (b *Board) Card(
	service string,
	kind string,
) *concern_card.Card {
	for _, c := range b.Cards {
		if c.Service == service && c.Kind == kind {
			return c
		}
	}

	result := concern_card.New(service, kind)
	b.Cards = append(b.Cards, result)

	return result
}
