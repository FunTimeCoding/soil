package service

import "github.com/funtimecoding/soil/pkg/provision/model/run"

func (s *Service) RecentWithStatus(
	limit int,
	status string,
) ([]run.Run, error) {
	return s.store.RecentWithStatus(limit, status)
}
