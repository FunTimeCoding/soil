package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewEnvironment(o ...stall_client.Option) *Client {
	var options []stall_client.Option

	if environment.Exists(goclaudeConstant.UntrustedEnvironment) {
		options = append(options, stall_client.WithUntrusted())
	}

	return New(
		locator.Environment(
			goclaudeConstant.HostEnvironment,
			goclaudeConstant.PortEnvironment,
			goclaudeConstant.InsecureEnvironment,
		),
		authorizer.Environment(
			goclaudeConstant.TokenEnvironment,
			constant.Identity.Name(),
		),
		append(options, o...)...,
	)
}
