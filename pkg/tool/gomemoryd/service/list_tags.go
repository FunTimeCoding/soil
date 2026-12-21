package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListTags() ([]memory_record.TagCount, error) {
	return s.store.ListTags()
}
