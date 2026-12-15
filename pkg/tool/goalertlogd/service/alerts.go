package service

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (s *Service) Alerts(name string) ([]record.Record, error) {
	return s.reader.ByName(name)
}
