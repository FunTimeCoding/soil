package client

import (
	gopostgresConstant "github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
)

func NewEnvironment(o ...Option) *Client {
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
