package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListDocumentSourced(
	scope string,
) ([]memory_record.SourcedMemory, error) {
	return s.store.ListDocumentSourced(scope)
}
