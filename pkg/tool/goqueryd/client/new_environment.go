package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
)

func NewEnvironment(o ...Option) *Client {
	return New(
		environmentLocator(),
		authorizer.Environment(
			constant.TokenEnvironment,
			constant.Identity.Name(),
		),
		o...,
	)
}
