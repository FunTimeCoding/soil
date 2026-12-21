package access_token

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (v *Verifier) ensureVerifier(x context.Context) (*oidc.IDTokenVerifier, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	if v.verifier != nil {
		return v.verifier, nil
	}

	p, e := oidc.NewProvider(
		oidc.ClientContext(x, v.pool.ExchangeClient()),
		v.issuer,
	)

	if e != nil {
		return nil, e
	}

	v.provider = p
	v.verifier = p.Verifier(&oidc.Config{ClientID: v.audience})

	return v.verifier, nil
}
