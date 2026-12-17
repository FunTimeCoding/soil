package entry_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

func (q *Query) Title(v string) *Query {
	q.selection.Criterion = constant.EntryTitleCriterion
	q.selection.Title = v
	q.selection.Identifier = ""

	return q
}
