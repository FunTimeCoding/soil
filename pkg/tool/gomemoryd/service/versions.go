package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) Versions(
	since string,
	limit int,
	offset int,
) ([]memory_record.Version, error) {
	return s.store.Versions(since, limit, offset)
}
