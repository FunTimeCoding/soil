package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (o *Tester) FreshPage() int {
	o.t.Helper()
	party := o.relyingParty()
	page := o.Exchange(
		party.Target(webConstant.FixtureFreshPath).WithCookie(
			o.walk(party.Target(webConstant.SignInPath)),
		),
	)
	errors.PanicClose(page.Body)

	return page.StatusCode
}
