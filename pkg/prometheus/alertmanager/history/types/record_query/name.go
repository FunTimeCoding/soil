package record_query

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{Criterion: constant.HistoryNameCriterion, Name: v}

	return q
}
