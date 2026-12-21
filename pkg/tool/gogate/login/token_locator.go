package login

import "context"

func (s *Client) tokenLocator(x context.Context) (string, error) {
	p, e := s.ensureProvider(x)

	if e != nil {
		return "", e
	}

	return p.Endpoint().TokenURL, nil
}
