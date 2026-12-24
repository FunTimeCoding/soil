package team_map

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team"
	"github.com/funtimecoding/soil/pkg/face"
)

type Map struct {
	Teams     []*team.Team
	TeamMap   map[string]*team.Team
	Keys      map[string]string
	nameAlias face.SliceAlias
}
