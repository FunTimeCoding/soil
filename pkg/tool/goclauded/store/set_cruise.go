package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/cruise_setting"
	"gorm.io/gorm/clause"
	"time"
)

func (s *Store) SetCruise(
	x context.Context,
	sessionIdentifier string,
	grace *time.Duration,
) error {
	v := cruise_setting.New(sessionIdentifier, grace)
	v.UpdateTime = s.clock()

	return s.database.WithContext(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{{Name: "session_identifier"}},
			DoUpdates: clause.Assignments(
				map[string]any{
					constant.GraceColumn: grace,
					"update_time":        v.UpdateTime,
				},
			),
		},
	).Create(v).Error
}
