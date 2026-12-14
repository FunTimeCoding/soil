package refresh_token_tester

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
)

func (o *Tester) Authorizer(
	directory string,
	store face.TokenStore,
) *refresh_token.Authorizer {
	o.t.Helper()
	result := refresh_token.New(
		o.Gate.Issuer(),
		"alfa",
		"bravo",
		directory,
		store,
	).WithTrust(o.Gate.Roots())
	o.t.Cleanup(result.Close)

	return result
}
