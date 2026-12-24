package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Service) FindLatestPulse(
	x context.Context,
	sessionIdentifier string,
) (*pulse.Pulse, bool, error) {
	return s.store.FindLatestPulse(x, sessionIdentifier)
}
