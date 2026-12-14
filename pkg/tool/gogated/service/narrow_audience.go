package service

import "authelia.com/provider/oauth2"

func (s *Service) NarrowAudience(q oauth2.AccessRequester) error {
	if len(oauth2.GetRequestedAudiences(q.GetRequestForm())) > 0 {
		return nil
	}

	a, okay := q.(*oauth2.AccessRequest)

	if !okay {
		return oauth2.ErrServerError.WithHint("unexpected request type")
	}

	a.RequestedAudience = nil
	a.GrantedAudience = nil

	return nil
}
