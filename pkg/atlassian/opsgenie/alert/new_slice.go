package alert

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/option"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/types/team_query"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func NewSlice(
	v []alert.Alert,
	p *option.Alert,
	verbose bool,
) []*Alert {
	var result []*Alert

	for _, a := range v {
		t := p.Team.Team(team_query.New().Identifier(a.OwnerTeamID))

		if t == nil {
			if t = p.Team.Guess(&a, verbose); t == nil {
				if verbose {
					console.Format("Team not found: %+v\n", a)
				}

				continue
			}
		}

		result = append(result, New(&a, p, t))
	}

	return result
}
