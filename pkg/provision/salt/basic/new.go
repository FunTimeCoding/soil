package basic

import (
	"github.com/funtimecoding/soil/pkg/provision/salt/session"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	base *locator.Locator,
	user string,
	password string,
	eauth string,
) *Client {
	s := session.New(newRequester(base), user, password, eauth)

	return &Client{
		base:    base,
		session: s,
		requester: newRequester(base).
			WithAuthorizer(s).
			WithHeader(webConstant.AcceptHeader, webConstant.Object),
	}
}
