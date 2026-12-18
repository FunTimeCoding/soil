package callback

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func NewEnvironment(
	x context.Context,
	verbose bool,
) *Server {
	return New(
		x,
		environment.FallbackInteger(
			constant.CallbackPortEnvironment,
			constant.ListenPort,
		),
		verbose,
	)
}
