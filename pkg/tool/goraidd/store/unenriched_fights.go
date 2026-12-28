package store

import (
	"context"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (s *Store) UnenrichedFights(x context.Context) ([]string, error) {
	var result []string
	e := s.mapper.WithContext(x).
		Model(fight.Stub()).
		Where(
			"NOT enriched AND filename LIKE ?",
			join.Empty("%", gw2Constant.ZippedLogSuffix),
		).
		Order("filename DESC").
		Pluck("filename", &result).
		Error

	return result, e
}
