package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score_mirror"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *Store) PutScores(
	x context.Context,
	scores []*score.Score,
	m *score_mirror.Mirror,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			if len(scores) > 0 {
				if e := t.Clauses(clause.OnConflict{UpdateAll: true}).
					CreateInBatches(scores, 500).Error; e != nil {
					return fmt.Errorf("save scores: %w", e)
				}
			}

			if e := t.Save(m).Error; e != nil {
				return fmt.Errorf("save score mirror: %w", e)
			}

			return nil
		},
	)
}
