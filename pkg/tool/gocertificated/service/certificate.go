package service

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"

func (s *Service) Certificate(serial string) (*record.Record, error) {
	return s.store.Certificate(serial)
}
