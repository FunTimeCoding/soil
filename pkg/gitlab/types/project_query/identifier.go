package project_query

import "github.com/funtimecoding/soil/pkg/gitlab/constant"

func (q *Query) Identifier(v int64) *Query {
	q.selection = Selection{
		Criterion:  constant.ProjectIdentifierCriterion,
		Identifier: v,
	}

	return q
}
