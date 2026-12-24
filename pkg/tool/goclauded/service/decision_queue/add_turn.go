package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
	"unicode/utf8"
)

func (s *Service) AddTurn(
	x context.Context,
	identifier uint,
	author constant.Author,
	content string,
) (*decision_turn.Turn, error) {
	if length := utf8.RuneCountInString(
		content,
	); length > constant.MaximumTurnLength {
		return nil, validation.New(
			"turn is %d characters, the limit is %d",
			length,
			constant.MaximumTurnLength,
		)
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if author == constant.AuthorSession {
		count, e := s.store.DecisionTurnCount(x, identifier, author)

		if e != nil {
			return nil, e
		}

		if count >= constant.MaximumTurnCount {
			return nil, conflict.Format(
				"this decision has used all %d session turns - clear it or open a new one under a new framing",
				constant.MaximumTurnCount,
			)
		}
	}

	t, f := s.store.AddDecisionTurn(x, identifier, author, content)

	if f != nil {
		return nil, f
	}

	s.notifier.NotifyDebounced()

	return t, nil
}
