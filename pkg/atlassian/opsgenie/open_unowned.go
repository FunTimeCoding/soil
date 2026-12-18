package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
)

func (c *Client) OpenUnowned(x context.Context) []*alert.Alert {
	return c.Search(x, "status:%s owner:NULL", constant.OpsgenieOpenStatus)
}
