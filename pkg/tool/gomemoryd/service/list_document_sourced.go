package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) ListDocumentSourced(
	x context.Context,
	scope string,
) ([]memory_record.SourcedMemory, error) {
	return s.store.ListDocumentSourced(x, scope)
}
