package team_map

import (
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
)

func (m *Map) Key(q *team_query.Query) string {
	t := m.Team(q)

	if t == nil {
		return constant.OpsgenieNoKey
	}

	if v, okay := m.Keys[t.Name]; okay {
		return v
	}

	return constant.OpsgenieNoKey
}
