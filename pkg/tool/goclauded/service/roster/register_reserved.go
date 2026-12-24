package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
)

func (s *Service) RegisterReserved(
	x context.Context,
	sessionIdentifier string,
	reserved string,
) (*ensure_result.Result, error) {
	result, e := s.store.EnsureReservedSession(x, sessionIdentifier, reserved)

	if e != nil {
		return nil, e
	}

	if result.Callsign == "" {
		return result, nil
	}

	if e := s.store.LogEvent(
		x,
		sessionIdentifier,
		constant.Register,
		result.Callsign,
		nil,
	); e != nil {
		return nil, e
	}

	s.notify()

	return result, nil
}
