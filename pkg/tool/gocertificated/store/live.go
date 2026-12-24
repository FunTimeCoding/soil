package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) Live(x context.Context) ([]record.Record, error) {
	var result []record.Record
	replaced := s.database.WithContext(x).
		Model(record.Stub()).
		Select(constant.ReplacesColumn).
		Where("replaces <> ''")

	return result, s.database.WithContext(x).
		Where("revoked_at IS NULL").
		Where("serial NOT IN (?)", replaced).
		Order("not_after").
		Find(&result).Error
}
