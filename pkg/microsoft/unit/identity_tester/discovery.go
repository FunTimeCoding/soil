package identity_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (o *Tester) Discovery() map[string]any {
	o.t.Helper()
	var result map[string]any
	assert.FatalOnError(
		o.t,
		o.requester.Notation(
			o.t.Context(),
			request.Absolute(
				join.Empty(
					o.Server.Issuer(),
					"/.well-known/openid-configuration",
				),
			),
			&result,
		),
	)

	return result
}
