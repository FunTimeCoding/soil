package pushover

import (
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func NewEnvironment() *Client {
	return New(
		locator.New(constant.Host).Base(constant.Base),
		environment.Required(constant.UserEnvironment),
		environment.Required(constant.TokenEnvironment),
	)
}
