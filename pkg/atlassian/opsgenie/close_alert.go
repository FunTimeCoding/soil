package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) CloseAlert(x context.Context, identifier string) *alert.AsyncAlertResult {
	result, e := c.teamClient.Alert.Close(
		x,
		&alert.CloseAlertRequest{
			IdentifierType:  alert.ALERTID,
			IdentifierValue: identifier,
		},
	)
	errors.PanicOnError(e)

	return result
}
