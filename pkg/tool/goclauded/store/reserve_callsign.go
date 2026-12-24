package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/callsign_reservation"
)

func (s *Store) ReserveCallsign(x context.Context) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	now := s.clock()

	if e := s.database.WithContext(x).Where(
		"reserve_time <= ?",
		now.Add(-constant.CallsignReservationWindow),
	).Delete(callsign_reservation.Stub()).Error; e != nil {
		return "", e
	}

	name, e := s.NextName(x)

	if e != nil || name == "" {
		return "", e
	}

	if f := s.database.WithContext(x).Create(
		callsign_reservation.New(name, now),
	).Error; f != nil {
		return "", f
	}

	return name, nil
}
