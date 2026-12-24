package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Store) UnpulsedCallsigns(x context.Context) ([]string, error) {
	var result []string

	return result, s.database.WithContext(x).Model(decision.Stub()).Where(
		"input_time IS NOT NULL AND pulse_time IS NULL",
	).Distinct().Order(constant.DecisionSessionColumn).Pluck(
		constant.DecisionSessionColumn,
		&result,
	).Error
}
