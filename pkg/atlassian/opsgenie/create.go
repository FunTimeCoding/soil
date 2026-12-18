package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) Create(
	x context.Context,
	email string,
	text string,
) *alert.AsyncAlertResult {
	result, e := c.teamClient.Alert.Create(
		x,
		&alert.CreateAlertRequest{User: email, Message: text},
	)
	errors.PanicOnError(e)

	return result
}
