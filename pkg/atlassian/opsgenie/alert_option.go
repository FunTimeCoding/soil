package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert/option"
)

func (c *Client) AlertOption(x context.Context) *option.Alert {
	return option.New(
		c.TeamMap(x),
		c.UserMap(x),
		c.webHost,
		c.shortAlert,
		c.shortUser,
		c.descriptionToName,
		c.parseDescription,
	)
}
