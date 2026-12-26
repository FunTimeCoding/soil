package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/context_load"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveContextLoads(x context.Context, loads []context_load.Load) error {
	if len(loads) == 0 {
		return nil
	}

	return s.database.WithContext(x).Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&loads, constant.InsertBatch).Error
}
