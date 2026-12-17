package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system"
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
		system.OpenBrowser(link)
	} else {
		console.Format("Link: %s\n", link)
	}

	c.callback.Start()
	code := c.callback.WaitCallback()
	console.Format("Callback code: %s\n", code)

	return c.exchange(x, o, code)
}
