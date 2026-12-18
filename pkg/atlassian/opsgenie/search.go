package opsgenie

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
	"github.com/funtimecoding/soil/pkg/errors"
	rawAlert "github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) Search(
	x context.Context,
	query string,
	a ...any,
) []*alert.Alert {
	if len(a) > 0 {
		query = fmt.Sprintf(query, a...)
	}

	var result []*alert.Alert
	var start int
	p := c.AlertOption(x)

	for {
		page, e := c.userClient.Alert.List(
			x,
			&rawAlert.ListAlertRequest{
				Limit:  constant.OpsgeniePageLimit,
				Offset: start,
				Query:  query,
			},
		)
		errors.PanicOnError(e)
		result = append(result, alert.NewSlice(page.Alerts, p, c.Verbose)...)

		if len(page.Alerts) < constant.OpsgeniePageLimit {
			break
		}

		start += constant.OpsgeniePageLimit
	}

	return c.processor().Process(result)
}
