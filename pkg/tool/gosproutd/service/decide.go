package service

import "github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"

func (s *Service) Decide(
	identifier uint,
	kind constant.InputKind,
	value string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.store.Decide(identifier, kind, constant.InputChannelQueue, value)
	s.notifier.NotifyDebounced()
}
