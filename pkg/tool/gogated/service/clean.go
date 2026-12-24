package service

import "context"

func (s *Service) Clean(x context.Context) []error {
	var result []error

	if e := s.store.CleanExpiredLoginSessions(x); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredAuthenticationSessions(x); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredPasskeyEnrolments(x); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredUsedChallenges(x); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredUsedNonces(x); e != nil {
		result = append(result, e)
	}

	return result
}
