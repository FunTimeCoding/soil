package chromium

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Client {
	return New(
		environment.Required(constant.ChromiumHostEnvironment),
		integers.MustParse(
			environment.Required(constant.ChromiumPortEnvironment),
		),
	)
}
