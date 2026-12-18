package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/team_map"
)

func (c *Client) TeamMap(x context.Context) *team_map.Map {
	if c.teamMap == nil {
		c.teamMap = team_map.New(c.Teams(x))
		c.teamMap.TagToName(c.tagToTeam)

		for name, key := range c.teamKeys {
			c.teamMap.AddKey(name, key)
		}
	}

	return c.teamMap
}
