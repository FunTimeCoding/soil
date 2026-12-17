package record_query

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func (q *Query) Identifiers(v []uint) *Query {
	q.selection = Selection{
		Criterion:   constant.HistoryIdentifiersCriterion,
		Identifiers: v,
	}

	return q
}
