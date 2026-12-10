package site

import "context"

func (s *Site) NewChat(x context.Context) {
	s.clickNew(x)
}
