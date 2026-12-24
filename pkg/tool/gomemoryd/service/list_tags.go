package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListTags(x context.Context) ([]memory_record.TagCount, error) {
	return s.store.ListTags(x)
}
