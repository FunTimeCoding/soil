package team_map

import (
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
)

func (m *Map) Team(q *team_query.Query) *team.Team {
	c := q.Criteria()

	switch c.Criterion {
	case constant.OpsgenieTeamIdentifierCriterion:
		return m.TeamMap[c.Identifier]
	case constant.OpsgenieTeamNameCriterion:
		for _, t := range m.Teams {
			if t.Name == c.Name {
				return t
			}
		}

		return nil
	default:
		return nil
	}
}
