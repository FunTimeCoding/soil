package fritz

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/digest"
)

func New(
	address string,
	user string,
	password string,
) *Client {
	errors.ExitMissing(address, "address")
	errors.ExitMissing(user, "user")
	errors.ExitMissing(password, "password")

	return &Client{
		requester: requester.New(locator.NewOrigin(address)).
			WithAuthorizer(digest.New(user, password)),
	}
}
