package client

import (
	gosqliteConstant "github.com/funtimecoding/soil/pkg/tool/gosqlite/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	return New(
		locator.Environment(
			gosqliteConstant.HostEnvironment,
			gosqliteConstant.PortEnvironment,
			gosqliteConstant.InsecureEnvironment,
		),
		authorizer.Environment(
			gosqliteConstant.TokenEnvironment,
			constant.Identity.Name(),
		),
		o...,
	)
}
