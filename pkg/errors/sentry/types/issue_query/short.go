package issue_query

import "github.com/funtimecoding/soil/pkg/errors/constant"

func (q *Query) Short(v string) *Query {
	q.selection.Criterion = constant.IssueShortCriterion
	q.selection.Short = v
	q.selection.Identifier = ""

	return q
}
