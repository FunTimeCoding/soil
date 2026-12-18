package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
)

func collect(
	x context.Context,
	c *opsgenie.Client,
) []*alert.Alert {
	return c.Open(x)
}
