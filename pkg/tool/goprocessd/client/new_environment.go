package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	var options []stall_client.Option

	if environment.Exists(constant.UntrustedEnvironment) {
		options = append(options, stall_client.WithUntrusted())
	}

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
		append(options, o...)...,
	)
}
