package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Service) ListSourceTypes(x context.Context) ([]record.SourceTypeTag, error) {
	return s.store.ListSourceTypes(x)
}
