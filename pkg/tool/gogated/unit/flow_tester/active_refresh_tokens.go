package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
)

func (o *Tester) ActiveRefreshTokens(clientIdentifier string) int {
	o.t.Helper()
	var result int64
	assert.FatalOnError(
		o.t,
		o.server.Database().
			Model(refresh_token.Stub()).
			Where(
				"client_identifier = ? AND active = ?",
				clientIdentifier,
				true,
			).
			Count(&result).
			Error,
	)

	return int(result)
}
