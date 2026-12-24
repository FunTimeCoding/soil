package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func (s *Store) OpenDecisions(x context.Context, frameIdentifier uint) ([]*decision.Decision, error) {
	var result []*decision.Decision

	return result, relational.ReadSnapshot(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			return t.Preload("Choices").Joins(
				"JOIN decision_frame ON decision_frame.decision_identifier = decision.identifier",
			).Where(
				"decision_frame.frame_identifier = ? AND decision.state = ? AND decision.resolution = ?",
				frameIdentifier,
				constant.StateOpen,
				"",
			).Order("decision.identifier").Find(&result).Error
		},
	)
}
