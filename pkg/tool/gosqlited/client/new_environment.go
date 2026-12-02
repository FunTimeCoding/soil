package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	gosqliteConstant "github.com/funtimecoding/soil/pkg/tool/gosqlite/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func NewEnvironment(o ...Option) *Client {
	return New(
		locator.Environment(
			gosqliteConstant.HostEnvironment,
			gosqliteConstant.PortEnvironment,
			gosqliteConstant.InsecureEnvironment,
		),
		environment.Required(gosqliteConstant.TokenEnvironment),
		o...,
	)
}
