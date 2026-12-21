package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (s *Store) MustPrune(cutoff time.Time) int {
	result, e := s.Prune(cutoff)
	errors.Panic(e)

	return result
}
