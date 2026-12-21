package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
)

func (o *Tester) AuthenticateAdministrator() (int, string) {
	o.t.Helper()
	page := o.Exchange(
		o.Target(webConstant.RootPath).WithCookie(
			o.walk(o.Target(webConstant.LoginPath)),
		),
	)
	defer errors.PanicClose(page.Body)
	b, e := io.ReadAll(page.Body)
	assert.NoError(o.t, e)

	return page.StatusCode, string(b)
}
