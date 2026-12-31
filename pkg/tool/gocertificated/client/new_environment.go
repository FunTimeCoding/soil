package client

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	return New(
		locator.Environment(
			constant.HostEnvironment,
			constant.PortEnvironment,
			constant.InsecureEnvironment,
		),
		authorizer.Environment(
			constant.TokenEnvironment,
			constant.Identity.Name(),
		),
		o...,
	)
}
