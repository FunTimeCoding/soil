package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/alert"
	"github.com/funtimecoding/soil/pkg/errors"
	rawAlert "github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) AddResponderUser(
	x context.Context,
	a *alert.Alert,
	user string,
) {
	_, e := c.teamClient.Alert.AddResponder(
		x,
		&rawAlert.AddResponderRequest{
			IdentifierType:  rawAlert.ALERTID,
			IdentifierValue: a.Identifier,
			Responder: rawAlert.Responder{
				Type: rawAlert.UserResponder,
				Name: user,
			},
		},
	)
	errors.PanicOnError(e)
}
