package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/base_directory"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) References(x context.Context, m *memory_record.Memory) []*memory_reference.Finding {
	if s.referenceRoot == "" || m.ProvenanceFile != "" {
		return nil
	}

	return memory_reference.Check(
		m.Content,
		base_directory.Parse(m.Metadata[constant.BaseKey]),
		lint.ReferenceResolver(x, s.referenceRoot),
		func(scope string, name string) bool {
			return s.named(x, scope, name)
		},
	)
}
