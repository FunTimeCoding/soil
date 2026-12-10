package message

import "github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"

func (s *Service) LatestPulses(
	sessionIdentifiers []string,
) (map[string]*pulse.Pulse, error) {
	return s.store.LatestPulses(sessionIdentifiers)
}
