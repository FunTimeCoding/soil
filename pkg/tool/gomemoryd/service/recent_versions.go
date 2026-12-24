package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) RecentVersions(
	x context.Context,
	since string,
	limit int,
) ([]memory_record.Version, error) {
	return s.store.RecentVersions(x, since, limit, s.hiddenTag)
}
