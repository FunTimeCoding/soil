package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) LatestImpressions(x context.Context, limit int) ([]memory_record.Impression, error) {
	return s.store.LatestImpressions(x, limit)
}
