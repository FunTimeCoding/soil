package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) AlertRecipients(x context.Context, identifier string) []alert.AlertRecipient {
	r, e := c.userClient.Alert.ListAlertRecipients(
		x,
		&alert.ListAlertRecipientRequest{
			IdentifierType:  alert.ALERTID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return r.AlertRecipients
}
