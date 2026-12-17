package user_query

import "github.com/funtimecoding/soil/pkg/tool/gogated/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection = Selection{
		Criterion:  constant.UserIdentifierCriterion,
		Identifier: v,
	}

	return q
}
