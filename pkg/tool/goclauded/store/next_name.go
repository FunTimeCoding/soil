package store

import (
	"context"
	"math/rand"
)

func (s *Store) NextName(x context.Context) (string, error) {
	available, e := s.AvailableNames(x)

	if e != nil {
		return "", e
	}

	if len(available) == 0 {
		return "", nil
	}

	return available[rand.Intn(len(available))], nil
}
