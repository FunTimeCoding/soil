package group_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{Criterion: constant.GroupNameCriterion, Name: v}

	return q
}
