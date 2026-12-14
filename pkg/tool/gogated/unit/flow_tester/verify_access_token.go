package flow_tester

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/assert"
)

func (o *Tester) VerifyAccessToken(
	token string,
	audience string,
) (*oidc.IDToken, error) {
	o.t.Helper()
	provider, e := oidc.NewProvider(
		oidc.ClientContext(o.t.Context(), o.server.Served().Client()),
		o.server.Issuer(),
	)
	assert.FatalOnError(o.t, e)

	return provider.Verifier(
		&oidc.Config{ClientID: audience, SkipClientIDCheck: audience == ""},
	).Verify(o.t.Context(), token)
}
