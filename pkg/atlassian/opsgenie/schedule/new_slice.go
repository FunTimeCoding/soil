package schedule

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team_map"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
	"github.com/opsgenie/opsgenie-go-sdk-v2/schedule"
)

func NewSlice(
	v []schedule.Schedule,
	m *team_map.Map,
) []*Schedule {
	var result []*Schedule

	for _, e := range v {
		result = append(
			result,
			New(&e, m.Team(team_query.New().Identifier(e.OwnerTeam.Id))),
		)
	}

	return result
}
