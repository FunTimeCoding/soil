package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
)

func (s *Store) ReportCandidates(x context.Context) ([]raid.Raid, error) {
	var result []raid.Raid
	e := s.mapper.WithContext(x).
		Where(constant.ReportCandidate).
		Order("date ASC").
		Find(&result).Error

	return result, e
}
