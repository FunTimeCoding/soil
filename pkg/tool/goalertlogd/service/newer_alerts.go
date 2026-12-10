package service

import "github.com/funtimecoding/soil/pkg/tool/goalertlogd/store/record"

func (s *Service) NewerAlerts(
	identifier uint,
	limit int,
) ([]record.Record, error) {
	return s.store.Newer(identifier, limit)
}
