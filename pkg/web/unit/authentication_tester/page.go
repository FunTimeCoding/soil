package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) Page(c *http.Cookie) *Reply {
	o.t.Helper()
	q := o.Party.Target(constant.RootPath)

	if c != nil {
		q.WithCookie(c)
	}

	return o.visit(q)
}
