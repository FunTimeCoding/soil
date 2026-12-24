package service

import "context"

func (s *Service) IsAdministrator(x context.Context, subject string) (bool, error) {
	if subject == "" {
		return false, nil
	}

	mail, e := s.store.UserMail(x, subject)

	if e != nil {
		return false, e
	}

	return mail == s.superUserMail, nil
}
