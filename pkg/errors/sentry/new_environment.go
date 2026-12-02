package sentry

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func NewEnvironment() *Client {
	return New(
		locator.New(environment.Required(constant.HostEnvironment)).
			Base(constant.Base).
			Trail(),
		environment.Required(constant.TokenEnvironment),
	)
}
