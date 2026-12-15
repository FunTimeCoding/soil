package service

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/status"

func (s *Service) Status() (*status.Status, error) {
	return s.reader.Status()
}
