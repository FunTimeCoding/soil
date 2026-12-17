package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/command_run"
)

func (s *Service) HostCommand(
	x context.Context,
	command string,
	host string,
	source string,
) (*command_run.Run, error) {
	return s.runner.HostCommand(x, command, host, source)
}
