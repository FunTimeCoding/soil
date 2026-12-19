package service

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/worker/process_supervisor"

func New(s *process_supervisor.Supervisor) *Service {
	return &Service{supervisor: s}
}
