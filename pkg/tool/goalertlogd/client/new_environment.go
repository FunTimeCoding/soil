package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
)

func NewEnvironment() *Client {
	return newAuthorized(
		locator.Environment(
			constant.HostEnvironment,
			constant.PortEnvironment,
			constant.InsecureEnvironment,
		),
		authorizer.Environment(
			constant.TokenEnvironment,
			constant.Identity.Name(),
		),
	)
}
