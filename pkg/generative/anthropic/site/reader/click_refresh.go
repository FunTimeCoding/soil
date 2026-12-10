package reader

import "context"

func (s *Reader) ClickRefresh(x context.Context) {
	if !s.Protocol.MustHasNodes(x, `button[aria-label="Refresh"]`) {
		return
	}

	s.Protocol.MustClickQuery(x, `button[aria-label="Refresh"]`)
}
