package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/command_run"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
)

type Runner interface {
	Control
	Trigger(request trigger.Request) error
	HostCommand(
		x context.Context,
		command string,
		host string,
		source string,
	) (*command_run.Run, error)
}
