package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func memoryDocument(m *memory_record.Memory) *document_projection.Document {
	return document_projection.NewDocument(
		memoryPath(m.Identifier),
		m.Content,
		pushMetadata(m),
	)
}
