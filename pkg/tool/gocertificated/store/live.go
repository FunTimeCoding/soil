package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
)

func (s *Store) Live() ([]record.Record, error) {
	var result []record.Record
	replaced := s.database.
		Model(record.Stub()).
		Select(constant.ReplacesColumn).
		Where("replaces <> ''")

	return result, s.database.
		Where("revoked_at IS NULL").
		Where("serial NOT IN (?)", replaced).
		Order("not_after").
		Find(&result).Error
}
