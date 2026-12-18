package service

import "github.com/funtimecoding/soil/pkg/provision/types/status"

func (s *Service) Status() (*status.Status, error) {
	return s.runner.Status()
}
