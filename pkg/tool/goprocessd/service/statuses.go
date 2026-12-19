package service

import "github.com/funtimecoding/soil/pkg/tool/goprocessd/types/status"

func (s *Service) Statuses() []*status.Status {
	return s.supervisor.Statuses()
}
