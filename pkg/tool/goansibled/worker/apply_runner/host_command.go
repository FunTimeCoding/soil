package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/command_run"
)

func (r *Runner) HostCommand(
	x context.Context,
	command string,
	host string,
	source string,
) (*command_run.Run, error) {
	return r.provision.HostCommand(x, command, host, source)
}
