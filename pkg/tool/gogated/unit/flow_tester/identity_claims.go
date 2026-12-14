package flow_tester

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/assert"
)

func (o *Tester) IdentityClaims(
	clientIdentifier string,
	token string,
) *Claims {
	o.t.Helper()
	p, e := oidc.NewProvider(
		oidc.ClientContext(o.t.Context(), o.server.Served().Client()),
		o.server.Issuer(),
	)
	assert.FatalOnError(o.t, e)
	verified, e := p.Verifier(&oidc.Config{ClientID: clientIdentifier}).Verify(
		o.t.Context(),
		token,
	)
	assert.FatalOnError(o.t, e)
	var result Claims
	assert.FatalOnError(o.t, verified.Claims(&result))

	return &result
}
