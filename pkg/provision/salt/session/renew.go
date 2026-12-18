package session

import "context"

func (s *Session) Renew(x context.Context) error {
	return s.Login(x)
}
