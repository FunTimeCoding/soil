package language_query

import "github.com/funtimecoding/soil/pkg/measure/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{Criterion: constant.LanguageNameCriterion, Name: v}

	return q
}
