package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Service) PendingPulses(x context.Context, sessionIdentifier string) ([]pulse.Pulse, error) {
	return s.store.PendingPulses(x, sessionIdentifier)
}
