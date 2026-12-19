package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"unicode/utf8"
)

func (s *Service) PushDecision(
	session string,
	prompt string,
	defaultAction string,
	labels []string,
	frames []string,
) (*decision.Decision, error) {
	if length := utf8.RuneCountInString(
		prompt,
	); length > constant.MaximumTurnLength {
		return nil, validation.New(
			"prompt is %d characters, the limit is %d - a prompt that does not fit is not ready to ask",
			length,
			constant.MaximumTurnLength,
		)
	}

	if defaultAction == "" {
		return nil, validation.New(
			"a decision needs a default action - what happens if it is never decided",
		)
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	d := s.store.PushDecision(session, prompt, defaultAction, labels, frames)
	s.notifier.NotifyDebounced()

	return d, nil
}
