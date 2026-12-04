package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (o *Tester) UnsignedPage() (int, string) {
	o.t.Helper()
	r := o.Exchange(o.relyingParty().Target(webConstant.RootPath))
	errors.PanicClose(r.Body)

	return r.StatusCode, r.Header.Get("Location")
}
