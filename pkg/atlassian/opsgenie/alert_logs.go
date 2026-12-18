package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) AlertLogs(x context.Context, identifier string) []alert.AlertLog {
	r, e := c.userClient.Alert.ListAlertLogs(
		x,
		&alert.ListAlertLogsRequest{
			IdentifierType:  alert.ALERTID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return r.AlertLog
}
