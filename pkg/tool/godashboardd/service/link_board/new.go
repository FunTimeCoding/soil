package link_board

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/store"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func New(
	b *board_definition.Definition,
	s *store.Store,
) *Service {
	result := &Service{store: s, labels: map[string]bool{}}

	for _, v := range b.Entries() {
		result.labels[v.Label] = true
	}

	return result
}
