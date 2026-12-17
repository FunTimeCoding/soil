package group_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

func (q *Query) Path(v string) *Query {
	q.selection = Selection{Criterion: constant.GroupPathCriterion, Path: v}

	return q
}
