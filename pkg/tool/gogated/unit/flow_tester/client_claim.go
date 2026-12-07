package flow_tester

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/assert"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (o *Tester) ClientClaim(verified *oidc.IDToken) string {
	o.t.Helper()
	var claims map[string]any
	assert.FatalOnError(o.t, verified.Claims(&claims))
	result, _ := claims[webConstant.ClientIdentifierClaim].(string)

	return result
}
