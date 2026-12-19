package service

import "github.com/funtimecoding/soil/pkg/tool/goagentd/worker/agent_runner"

func New(r *agent_runner.Runner) *Service {
	return &Service{runner: r}
}
