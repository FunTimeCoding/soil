package reader

import "context"

func (s *Reader) OpenWeek(x context.Context) {
	closed := `button[data-testid="pace-week-toggle"][aria-expanded="false"]`

	if !s.Protocol.MustHasNodes(x, closed) {
		return
	}

	s.Protocol.MustClickQuery(x, closed)
}
