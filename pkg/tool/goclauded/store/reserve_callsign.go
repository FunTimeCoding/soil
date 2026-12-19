package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/callsign_reservation"
)

func (s *Store) ReserveCallsign() (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	now := s.clock()

	if e := s.database.Where(
		"reserve_time <= ?",
		now.Add(-constant.CallsignReservationWindow),
	).Delete(callsign_reservation.Stub()).Error; e != nil {
		return "", e
	}

	name, e := s.NextName()

	if e != nil || name == "" {
		return "", e
	}

	if f := s.database.Create(callsign_reservation.New(name, now)).Error; f != nil {
		return "", f
	}

	return name, nil
}
