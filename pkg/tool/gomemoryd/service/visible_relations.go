package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Service) VisibleRelations(x context.Context) ([]memory_record.RelationOverview, error) {
	relations, e := s.store.ListRelations(x)

	if e != nil {
		return nil, e
	}

	hidden, f := s.HiddenIdentifiers(x)

	if f != nil {
		return nil, f
	}

	result := make([]memory_record.RelationOverview, 0, len(relations))

	for _, v := range relations {
		if hidden[v.SourceIdentifier] || hidden[v.TargetIdentifier] {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
