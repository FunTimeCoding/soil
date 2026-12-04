package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
)

func (o *Tester) Authorize(
	clientIdentifier string,
	redirectLocator string,
) *result.Authorize {
	o.t.Helper()

	return o.AuthorizeAs(
		clientIdentifier,
		redirectLocator,
		"openid offline",
		constant.FixtureMail,
		constant.FixturePassword,
		"",
	)
}
