package record_query

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (q *Query) Window(v *window.Window) *Query {
	q.selection = Selection{
		Criterion: constant.HistoryWindowCriterion,
		Window:    v,
	}

	return q
}
