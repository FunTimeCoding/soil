package store

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"time"
)

func (s *Store) LastSuccesses(scopes []string) (map[string]time.Time, error) {
	var identifiers []uint

	if e := s.mapper.
		Table(s.tableName).
		Select("max(id)").
		Where("status = ? AND scope IN ?", constant.StoreStatusSuccess, scopes).
		Group(constant.ScopeColumn).
		Scan(&identifiers).Error; e != nil {
		return nil, e
	}
	result := map[string]time.Time{}

	if len(identifiers) == 0 {
		return result, nil
	}

	var runs []run.Run

	if e := s.mapper.
		Table(s.tableName).
		Where("id IN ?", identifiers).
		Find(&runs).Error; e != nil {
		return nil, e
	}

	for _, r := range runs {
		result[r.Scope] = r.CreatedAt
	}

	return result, nil
}
