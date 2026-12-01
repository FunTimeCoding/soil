package pushover

import (
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

func New(
	user string,
	token string,
) *Client {
	return &Client{
		user:  user,
		token: token,
		requester: requester.New(
			locator.New(constant.Host).Base(constant.Base),
		),
	}
}
