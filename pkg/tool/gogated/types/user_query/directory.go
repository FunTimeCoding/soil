package user_query

import "github.com/funtimecoding/soil/pkg/tool/gogated/constant"

func (q *Query) Directory(v string) *Query {
	q.selection = Selection{
		Criterion: constant.UserDirectoryCriterion,
		Directory: v,
	}

	return q
}
