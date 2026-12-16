package service

import "context"

func (s *Service) Clean(context.Context) []error {
	var result []error

	if e := s.store.CleanExpiredLoginSessions(); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredAuthenticationSessions(); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredPasskeyEnrolments(); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredUsedChallenges(); e != nil {
		result = append(result, e)
	}

	if e := s.store.CleanExpiredUsedNonces(); e != nil {
		result = append(result, e)
	}

	return result
}
