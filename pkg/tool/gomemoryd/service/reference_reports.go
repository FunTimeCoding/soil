package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/base_directory"
)

func (s *Service) ReferenceReports(x context.Context) ([]*memory_reference.Report, error) {
	if s.referenceRoot == "" {
		return nil, unrooted()
	}

	memories, e := s.ListFullMemories(x, "", constant.AllScope)

	if e != nil {
		return nil, e
	}

	r := lint.ReferenceResolver(x, s.referenceRoot)
	var result []*memory_reference.Report

	for _, m := range memories {
		if m.ProvenanceFile != "" {
			continue
		}

		f := memory_reference.Check(
			m.Content,
			base_directory.Parse(m.Metadata[constant.BaseKey]),
			r,
			func(scope string, name string) bool {
				return s.named(x, scope, name)
			},
		)

		if len(f) > 0 {
			result = append(
				result,
				memory_reference.NewReport(m.Identifier, m.Name, f),
			)
		}
	}

	return result, nil
}
