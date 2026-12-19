package service

import "github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"

func (s *Service) Clear(
	identifier uint,
	line string,
	heard string,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if heard != "" && s.store.DecisionState(
		identifier,
	) == constant.StateOpen {
		s.store.Decide(
			identifier,
			constant.InputKindOther,
			constant.InputChannelConversation,
			heard,
		)
	}

	resolution := constant.ResolutionDefault

	if s.store.DecisionState(identifier) == constant.StateDecided {
		resolution = constant.ResolutionInput
	}

	s.store.Clear(identifier, line, resolution)
	s.notifier.NotifyDebounced()
}
