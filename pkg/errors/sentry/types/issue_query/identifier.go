package issue_query

import "github.com/funtimecoding/soil/pkg/errors/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection.Criterion = constant.IssueIdentifierCriterion
	q.selection.Identifier = v
	q.selection.Short = ""

	return q
}
