package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
)

func (s *Store) MustRecords(q *record_query.Query) []record.Record {
	result, e := s.Records(q)
	errors.PanicOnError(e)

	return result
}
