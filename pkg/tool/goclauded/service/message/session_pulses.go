package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Service) SessionPulses(x context.Context, sessionIdentifier string) ([]pulse.Pulse, error) {
	return s.store.SessionPulses(x, sessionIdentifier)
}
