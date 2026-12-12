package service

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"

func (s *Service) Live() ([]record.Record, error) {
	return s.store.Live()
}
