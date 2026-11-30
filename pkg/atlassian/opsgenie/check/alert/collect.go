package alert

import (
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
)

func collect(c *opsgenie.Client) []*alert.Alert {
	return c.Open()
}
