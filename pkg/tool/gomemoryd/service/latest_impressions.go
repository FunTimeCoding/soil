package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) LatestImpressions(limit int) ([]memory_record.Impression, error) {
	return s.store.LatestImpressions(limit)
}
