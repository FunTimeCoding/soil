package service

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"

type Service struct {
	supervisor *process_supervisor.Supervisor
}
