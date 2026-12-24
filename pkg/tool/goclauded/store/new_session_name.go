package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/callsign_reservation"
)

func (s *Store) newSessionName(x context.Context, reserved string) (string, error) {
	if reserved != "" {
		taken := s.database.WithContext(x).Where(
			"callsign = ? AND reserve_time > ?",
			reserved,
			s.clock().Add(-constant.CallsignReservationWindow),
		).Delete(callsign_reservation.Stub())

		if taken.Error != nil {
			return "", taken.Error
		}

		if taken.RowsAffected > 0 {
			return reserved, nil
		}
	}

	return s.NextName(x)
}
