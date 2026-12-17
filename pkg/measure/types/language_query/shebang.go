package language_query

import "github.com/funtimecoding/soil/pkg/measure/constant"

func (q *Query) Shebang(v string) *Query {
	q.selection = Selection{
		Criterion: constant.LanguageShebangCriterion,
		Shebang:   v,
	}

	return q
}
