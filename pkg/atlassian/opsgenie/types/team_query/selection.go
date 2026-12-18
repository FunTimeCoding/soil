package team_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

type Selection struct {
	Criterion  constant.OpsgenieTeamCriterion
	Identifier string
	Name       string
}
