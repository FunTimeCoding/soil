package site

import "context"

func (s *Site) readMemories(x context.Context) string {
	if !s.session.MustHasNodes(x, `//table`) {
		return ""
	}

	s.session.MustWaitVisible(x, `//table//tbody/div[1]`)

	return s.session.MustOuter(x, "table")
}
