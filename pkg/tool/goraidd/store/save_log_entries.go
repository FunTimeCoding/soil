package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (s *Store) SaveLogEntries(x context.Context, logs []*log.Log) (int, error) {
	result := 0

	for _, l := range logs {
		f := fight.Stub()
		f.Filename = l.Raw.FileName
		f.Timestamp = l.Time
		f.MapIdentifier = l.Raw.MapIdentifier
		f.AlliedCount = len(l.Raw.Players)
		r := s.mapper.WithContext(x).Where("filename = ?", f.Filename).FirstOrCreate(
			f,
		)

		if r.Error != nil {
			return result, r.Error
		}

		if r.RowsAffected > 0 {
			result++
		}
	}

	return result, nil
}
