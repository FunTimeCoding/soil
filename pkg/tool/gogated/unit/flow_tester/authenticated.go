package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
)

func (o *Tester) Authenticated(
	r *register_client.Response,
	mail string,
	password string,
	source string,
) (*result.Authorize, *result.Token) {
	o.t.Helper()
	a := o.AuthorizeAs(
		r.ClientIdentifier,
		r.RedirectLocators[0],
		"openid offline",
		mail,
		password,
		source,
	)

	return a, o.ExchangeCode(r.ClientIdentifier, r.ClientSecret, a)
}
