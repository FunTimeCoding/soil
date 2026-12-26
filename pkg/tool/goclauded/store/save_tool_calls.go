package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveToolCalls(
	x context.Context,
	calls []*tool_call.Call,
) error {
	if len(calls) == 0 {
		return nil
	}

	return s.database.WithContext(x).Clauses(
		clause.OnConflict{DoNothing: true},
	).CreateInBatches(&calls, constant.InsertBatch).Error
}
