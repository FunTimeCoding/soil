package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Service) Certificate(x context.Context, serial string) (*record.Record, error) {
	return s.store.Certificate(x, serial)
}
