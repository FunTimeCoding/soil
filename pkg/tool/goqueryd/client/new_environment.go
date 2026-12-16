package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	return New(
		environmentLocator(),
		authorizer.Environment(
			constant.TokenEnvironment,
			constant.Identity.Name(),
		),
		o...,
	)
}
