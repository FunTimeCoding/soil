package concern_overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
)

func (s *Service) Refresh(x context.Context) []error {
	b, e := s.read(x)

	if e != nil {
		last := s.Board()
		b = concern_board.New()
		b.Cards = last.Cards
		b.Read = last.Read
		b.Reason = e.Error()
	}

	s.mutex.Lock()
	s.board = b
	s.mutex.Unlock()
	s.notifier.NotifyDebounced()

	if e != nil {
		return []error{e}
	}

	return nil
}
