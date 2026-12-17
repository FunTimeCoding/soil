package user_query

import "github.com/funtimecoding/soil/pkg/tool/gogated/constant"

func (q *Query) Mail(v string) *Query {
	q.selection = Selection{Criterion: constant.UserMailCriterion, Mail: v}

	return q
}
