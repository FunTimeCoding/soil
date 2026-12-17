package board_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

func (q *Query) Identifier(v int) *Query {
	q.selection = Selection{
		Criterion:  constant.JiraBoardIdentifierCriterion,
		Identifier: v,
	}

	return q
}
