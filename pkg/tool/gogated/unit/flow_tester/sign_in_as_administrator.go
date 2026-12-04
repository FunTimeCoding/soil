package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
)

func (o *Tester) SignInAsAdministrator() (int, string) {
	o.t.Helper()
	page := o.Exchange(
		o.Target(webConstant.RootPath).WithCookie(
			o.walk(o.Target(webConstant.SignInPath)),
		),
	)
	defer errors.PanicClose(page.Body)
	b, e := io.ReadAll(page.Body)
	assert.FatalOnError(o.t, e)

	return page.StatusCode, string(b)
}
