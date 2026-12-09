package sign_in

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (s *SignIn) context(x context.Context) context.Context {
	return oidc.ClientContext(x, s.pool.Client())
}
