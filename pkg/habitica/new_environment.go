package habitica

import (
	"github.com/funtimecoding/soil/pkg/habitica/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func NewEnvironment() *Client {
	return New(
		locator.New(environment.Required(constant.HostEnvironment)),
		environment.Required(constant.UserEnvironment),
		environment.Required(constant.TokenEnvironment),
	)
}
