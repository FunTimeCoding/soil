package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"time"
)

func (s *Service) RecentImpressions(span time.Duration) ([]memory_record.Impression, error) {
	return s.store.RecentImpressions(windowStart(s.clock(), span))
}
