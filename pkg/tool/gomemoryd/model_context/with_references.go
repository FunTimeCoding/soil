package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/reference"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"
)

func (s *Server) withReferences(
	x context.Context,
	text string,
	m *record.Memory,
) string {
	findings := s.service.References(x, m)

	if len(findings) == 0 {
		return text
	}

	return join.NewLine(
		append(
			[]string{text, constant.ReferenceHeader},
			reference.Lines(findings)...,
		),
	)
}
