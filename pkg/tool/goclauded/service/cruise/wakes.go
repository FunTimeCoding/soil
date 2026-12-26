package cruise

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/cruise_reading"
)

func (s *Service) wakes(x context.Context, sessionIdentifier string) (bool, error) {
	v, found, e := s.store.FindSession(x, sessionIdentifier)

	if e != nil || !found {
		return false, e
	}

	setting, f := s.store.CruiseSetting(x, sessionIdentifier)

	if f != nil {
		return false, f
	}

	return cruise_reading.Read(v, s.Grace(setting)).Wakes(s.clock()), nil
}
