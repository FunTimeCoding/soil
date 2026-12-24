package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"unicode/utf8"
)

func (s *Service) PushDecision(
	x context.Context,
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
	d, e := s.store.PushDecision(
		x,
		session,
		prompt,
		defaultAction,
		labels,
		frames,
	)

	if e != nil {
		return nil, e
	}

	s.notifier.NotifyDebounced()

	return d, nil
}
