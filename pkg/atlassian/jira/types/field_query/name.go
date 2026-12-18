package field_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{Criterion: constant.JiraFieldNameCriterion, Name: v}

	return q
}
