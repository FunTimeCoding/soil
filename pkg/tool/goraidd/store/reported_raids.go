package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
)

func (s *Store) ReportedRaids(x context.Context) ([]raid.Raid, error) {
	var result []raid.Raid
	e := s.mapper.WithContext(x).Where("report <> ''").Find(&result).Error

	return result, e
}
