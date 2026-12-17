package user_query

import "github.com/funtimecoding/soil/pkg/chat/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection = Selection{
		Criterion:  constant.MattermostUserIdentifierCriterion,
		Identifier: v,
	}

	return q
}
