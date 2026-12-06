package client

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func (c *Client) postLogoutLocator() string {
	return join.Empty(
		strings.TrimSuffix(c.callbackLocator, constant.CallbackPath),
		constant.RootPath,
	)
}
