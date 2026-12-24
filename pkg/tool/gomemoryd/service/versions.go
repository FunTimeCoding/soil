package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) Versions(
	x context.Context,
	since string,
	limit int,
	offset int,
) ([]memory_record.Version, error) {
	return s.store.Versions(x, since, limit, offset)
}
