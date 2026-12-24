package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Decide(
	x context.Context,
	identifier uint,
	kind constant.InputKind,
	value string,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.Decide(
		x,
		identifier,
		kind,
		constant.InputChannelQueue,
		value,
	); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
