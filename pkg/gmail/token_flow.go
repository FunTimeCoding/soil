package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/authorization/callback"
	"golang.org/x/oauth2"
)

func (c *Client) tokenFlow(
	x context.Context,
	o *oauth2.Config,
	skipExisting bool,
) *oauth2.Token {
	if !skipExisting {
		if t := c.selectExistingToken(); t != nil {
			return t
		}
	}

	link := o.AuthCodeURL("state-token", oauth2.AccessTypeOffline)

	if !skipExisting {
		system.OpenBrowser(x, link)
	} else {
		console.Format("Link: %s\n", link)
	}

	s := callback.NewEnvironment(x, false)
	s.Start(x)
	defer s.Close()
	code := s.WaitCallback(x)
	console.Format("Callback code: %s\n", code)

	return c.exchange(x, o, code)
}
