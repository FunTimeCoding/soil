package sentry

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	base *locator.Locator,
	token string,
) *Client {
	errors.FatalOnEmpty(token, "token")

	return &Client{basic: basic.New(base, token)}
}
