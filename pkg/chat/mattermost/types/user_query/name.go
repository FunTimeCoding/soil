package user_query

import "github.com/funtimecoding/soil/pkg/chat/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{
		Criterion: constant.MattermostUserNameCriterion,
		Name:      v,
	}

	return q
}
