package entry_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection.Criterion = constant.EntryIdentifierCriterion
	q.selection.Identifier = v
	q.selection.Title = ""

	return q
}
