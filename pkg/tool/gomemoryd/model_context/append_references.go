package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Server) appendReferences(
	x context.Context,
	text string,
	m *memory_record.Memory,
) string {
	findings := s.service.References(x, m)

	if len(findings) == 0 {
		return text
	}

	return join.NewLine(
		append(
			[]string{text, constant.ReferenceHeader},
			memory_reference.Lines(findings)...,
		),
	)
}
