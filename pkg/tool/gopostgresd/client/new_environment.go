package client

import (
	gopostgresConstant "github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	return New(
		locator.Environment(
			gopostgresConstant.HostEnvironment,
			gopostgresConstant.PortEnvironment,
			gopostgresConstant.InsecureEnvironment,
		),
		authorizer.Environment(
			gopostgresConstant.TokenEnvironment,
			constant.Identity.Name(),
		),
		o...,
	)
}
