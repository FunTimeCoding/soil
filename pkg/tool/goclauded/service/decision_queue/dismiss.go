package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Dismiss(
	x context.Context,
	identifier uint,
	state constant.State,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.DismissDecision(x, identifier, state); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
