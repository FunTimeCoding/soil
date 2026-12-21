package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DefaultTeam(x context.Context) (*model.Team, error) {
	c.defaults.Lock()
	defer c.defaults.Unlock()

	if c.team != nil {
		return c.team, nil
	}

	if c.teamName == "" {
		return nil, not_configured.Format("no default team configured")
	}

	result, e := c.Team(x, c.teamName)

	if e != nil {
		return nil, e
	}

	c.team = result

	return result, nil
}
