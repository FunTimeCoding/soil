package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Service) Live(x context.Context) ([]record.Record, error) {
	return s.store.Live(x)
}
