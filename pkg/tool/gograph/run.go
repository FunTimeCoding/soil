package gograph

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/microsoft/graph"
	"golang.org/x/oauth2"
)

func Run(c *graph.Client) error {
	e := c.Login(
		context.Background(),
		func(a *oauth2.DeviceAuthResponse) {
			console.Format(
				"Open %s and enter %s\n",
				a.VerificationURI,
				a.UserCode,
			)
		},
	)

	if e != nil {
		return e
	}

	console.Format("Signed in; the token is in the Keychain.\n")

	return nil
}
