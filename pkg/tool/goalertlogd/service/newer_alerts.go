package service

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Service) NewerAlerts(
	identifier uint,
	limit int,
) ([]record.Record, error) {
	return s.reader.Newer(identifier, limit)
}
