package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Service) Authority(x context.Context, name string) (*record.Record, error) {
	return s.store.Authority(x, name)
}
