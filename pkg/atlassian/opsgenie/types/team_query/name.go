package team_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

func (q *Query) Name(v string) *Query {
	q.selection = Selection{
		Criterion: constant.OpsgenieTeamNameCriterion,
		Name:      v,
	}

	return q
}
