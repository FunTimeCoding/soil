package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"time"
)

func (s *Server) EmptyContentParent() int64 {
	s.t.Helper()
	p := save_option.New()
	p.Name = "Document"
	p.Content = ""
	p.Description = "document description"
	p.Type = "reference"
	p.ProvenanceFile = "canon/Document.yaml"
	identifier, e := s.store.CreateMemory(s.t.Context(), p, time.Now())
	assert.NoError(s.t, e)

	return identifier
}
