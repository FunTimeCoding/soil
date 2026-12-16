package band

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/digest"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	address string,
	user string,
	password string,
) *Client {
	errors.FatalOnEmpty(address, "address")
	errors.FatalOnEmpty(user, "user")
	errors.FatalOnEmpty(password, "password")
	p := stall_client.New().Untrusted().Build()

	return &Client{
		base: address,
		requester: requester.New(locator.NewOrigin(address)).
			WithClient(p.Client()).
			WithAuthorizer(digest.New(user, password)),
		pool: p,
	}
}
