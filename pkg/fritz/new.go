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
	errors.FatalOnEmpty(address, "address")
	errors.FatalOnEmpty(user, "user")
	errors.FatalOnEmpty(password, "password")

	return &Client{
		requester: requester.New(locator.NewOrigin(address)).
			WithAuthorizer(digest.New(user, password)),
	}
}
