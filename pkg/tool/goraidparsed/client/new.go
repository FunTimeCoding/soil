package client

import (
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
)

func New(
	l *locator.Locator,
	token string,
) *Client {
	return newAuthorized(l, bearer.New(token))
}
