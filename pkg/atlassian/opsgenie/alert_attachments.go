package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) AlertAttachments(x context.Context, identifier string) []alert.ListedAttachment {
	r, e := c.userClient.Alert.ListAlertsAttachments(
		x,
		&alert.ListAttachmentsRequest{
			IdentifierType:  alert.ALERTID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return r.Attachment
}
