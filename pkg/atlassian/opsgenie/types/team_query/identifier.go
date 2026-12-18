package team_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

func (q *Query) Identifier(v string) *Query {
	q.selection = Selection{
		Criterion:  constant.OpsgenieTeamIdentifierCriterion,
		Identifier: v,
	}

	return q
}
