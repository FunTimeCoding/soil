package sign_in

import "context"

func (s *SignIn) tokenLocator(x context.Context) (string, error) {
	p, e := s.ensureProvider(x)

	if e != nil {
		return "", e
	}

	return p.Endpoint().TokenURL, nil
}
