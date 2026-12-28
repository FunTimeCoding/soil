package pushover

import (
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

func New(
	base *locator.Locator,
	user string,
	token string,
) *Client {
	return &Client{
		base:      base,
		user:      user,
		token:     token,
		requester: requester.New(base),
	}
}
