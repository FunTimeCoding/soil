package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
)

func (c *Client) Open(x context.Context) []*alert.Alert {
	return c.Search(x, "status:%s", constant.OpsgenieOpenStatus)
}
