package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team"
	"github.com/funtimecoding/soil/pkg/errors"
	rawTeam "github.com/opsgenie/opsgenie-go-sdk-v2/team"
)

func (c *Client) Teams(x context.Context) []*team.Team {
	result, e := c.userClient.Team.List(x, &rawTeam.ListTeamRequest{})
	errors.PanicOnError(e)

	return team.NewSlice(result.Teams)
}
