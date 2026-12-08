package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	goclaudeConstant "github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
)

func NewEnvironment(o ...Option) *Client {
	var options []Option

	if environment.Exists(goclaudeConstant.UntrustedEnvironment) {
		options = append(options, WithUntrusted())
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
