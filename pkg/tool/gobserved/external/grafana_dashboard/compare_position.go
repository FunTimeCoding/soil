package grafana_dashboard

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func comparePosition(
	a *request.Panel,
	b *request.Panel,
) int {
	if a.Position == nil || b.Position == nil {
		return 0
	}

	return cmp.Or(
		cmp.Compare(a.Position.Y, b.Position.Y),
		cmp.Compare(a.Position.X, b.Position.X),
	)
}
