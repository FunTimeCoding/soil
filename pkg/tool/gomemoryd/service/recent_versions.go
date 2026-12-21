package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) RecentVersions(
	since string,
	limit int,
) ([]memory_record.Version, error) {
	return s.store.RecentVersions(since, limit, s.hiddenTag)
}
