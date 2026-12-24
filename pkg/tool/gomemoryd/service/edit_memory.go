package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
)

func (s *Service) EditMemory(
	x context.Context,
	identifier int64,
	o *save_option.Option,
) (*memory_record.Memory, []*memory_record.Memory, error) {
	existing, e := s.store.GetMemory(x, identifier)

	if e != nil {
		return nil, nil, e
	}

	if existing.ProvenanceFile != "" {
		return nil, nil, forbidden.Format(
			"memory %d is document-sourced and read-only; edit %s",
			identifier,
			existing.ProvenanceFile,
		)
	}

	return s.UpdateMemory(x, identifier, o)
}
