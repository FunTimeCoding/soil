package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Service) LatestPulses(
	x context.Context,
	sessionIdentifiers []string,
) (map[string]*pulse.Pulse, error) {
	return s.store.LatestPulses(x, sessionIdentifiers)
}
