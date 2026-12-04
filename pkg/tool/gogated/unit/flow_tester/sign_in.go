package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
)

func (o *Tester) SignIn() string {
	o.t.Helper()
	party := o.relyingParty()
	page := o.Exchange(
		party.Target(webConstant.RootPath).WithCookie(
			o.walk(party.Target(webConstant.SignInPath)),
		),
	)
	defer errors.PanicClose(page.Body)
	assert.Integer(o.t, http.StatusOK, page.StatusCode)
	b, e := io.ReadAll(page.Body)
	assert.FatalOnError(o.t, e)

	return string(b)
}
