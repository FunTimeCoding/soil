package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/store/record"
)

func (s *Store) MustRecords(name string) []record.Record {
	result, e := s.Records(name)
	errors.PanicOnError(e)

	return result
}
