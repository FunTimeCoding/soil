package opsgenie

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/alert_enricher"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/detail"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/client"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team_map"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/user_map"
	"github.com/funtimecoding/soil/pkg/face"
)

type Client struct {
	webHost           string
	teamMap           *team_map.Map
	teamKeys          map[string]string
	userMap           *user_map.Map
	userClient        *client.Client
	teamClient        *client.Client
	shortUser         face.StringAlias
	shortAlert        face.StringAlias
	descriptionToName face.StringAlias
	tagToTeam         face.SliceAlias
	parseDescription  detail.Parser
	enricher          *alert_enricher.Enricher
	Verbose           bool
}
