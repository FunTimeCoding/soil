package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"time"
)

func (s *Service) RecentImpressions(x context.Context, span time.Duration) ([]memory_record.Impression, error) {
	return s.store.RecentImpressions(x, windowStart(s.clock(), span))
}
