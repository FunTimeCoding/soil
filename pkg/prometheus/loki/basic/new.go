package basic

import (
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/basic"
)

func New(
	base *locator.Locator,
	user string,
	password string,
	verbose bool,
) *Client {
	r := requester.New(base).WithSubject("loki").WithReason(reason)

	if user != "" || password != "" {
		r.WithAuthorizer(basic.New(user, password))
	}

	return &Client{requester: r, base: base, verbose: verbose}
}
