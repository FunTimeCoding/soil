package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/token_file"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewServiceAccount(o ...stall_client.Option) *Client {
	return New(
		locator.Environment(
			constant.HostEnvironment,
			constant.PortEnvironment,
			constant.InsecureEnvironment,
		),
		token_file.New(environment.Required(constant.TokenFileEnvironment)),
		o...,
	)
}
