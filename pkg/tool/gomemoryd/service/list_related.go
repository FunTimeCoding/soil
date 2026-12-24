package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListRelated(x context.Context, identifier int64) ([]memory_record.Related, error) {
	return s.store.ListRelated(x, identifier)
}
