package concern_board

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"

type Board struct {
	Cards  []*concern_card.Card
	Read   bool
	Reason string
}
