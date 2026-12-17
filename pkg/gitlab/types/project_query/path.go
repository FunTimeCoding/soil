package project_query

import "github.com/funtimecoding/soil/pkg/gitlab/constant"

func (q *Query) Path(v string) *Query {
	q.selection = Selection{Criterion: constant.ProjectPathCriterion, Path: v}

	return q
}
