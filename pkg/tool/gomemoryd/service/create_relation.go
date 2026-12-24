package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"slices"
)

func (s *Service) CreateRelation(
	x context.Context,
	sourceIdentifier int64,
	targetIdentifier int64,
	relationType string,
) error {
	if relationType != "" &&
		!slices.Contains(constant.RelationTypes, relationType) {
		return validation.New("unknown relation type: %s", relationType)
	}

	for _, identifier := range []int64{sourceIdentifier, targetIdentifier} {
		if _, e := s.store.GetMemory(x, identifier); e != nil {
			return e
		}
	}

	return s.store.CreateRelation(
		x,
		sourceIdentifier,
		targetIdentifier,
		relationType,
		s.clock(),
	)
}
