package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) AlertNotes(x context.Context, identifier string) []alert.AlertNote {
	r, e := c.userClient.Alert.ListAlertNotes(
		x,
		&alert.ListAlertNotesRequest{
			IdentifierType:  alert.ALERTID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return r.AlertLog
}
