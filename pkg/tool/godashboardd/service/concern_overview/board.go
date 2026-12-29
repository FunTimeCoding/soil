package concern_overview

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"

func (s *Service) Board() *concern_board.Board {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.board
}
