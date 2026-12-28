package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (s *Service) projection(collection string) *document_projection.Projection {
	return document_projection.New(
		s.query,
		s.guard,
		collection,
		constant.MemorySourceType,
	)
}
