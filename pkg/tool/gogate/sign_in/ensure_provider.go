package sign_in

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (s *SignIn) ensureProvider(x context.Context) (*oidc.Provider, error) {
	if s.provider != nil {
		return s.provider, nil
	}

	p, e := oidc.NewProvider(s.context(x), s.issuer)

	if e != nil {
		return nil, e
	}

	s.provider = p

	return p, nil
}
