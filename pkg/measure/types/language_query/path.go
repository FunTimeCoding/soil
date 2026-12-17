package language_query

import "github.com/funtimecoding/soil/pkg/measure/constant"

func (q *Query) Path(v string) *Query {
	q.selection = Selection{Criterion: constant.LanguagePathCriterion, Path: v}

	return q
}
