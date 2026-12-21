package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DefaultTeam(context.Context) (*model.Team, error) {
	return &model.Team{Id: "team", Name: "team"}, c.Failure
}
