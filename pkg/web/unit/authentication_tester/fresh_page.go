package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) FreshPage(
	method string,
	c *http.Cookie,
) *Reply {
	o.t.Helper()
	q := o.Party.Target(constant.FixtureFreshPath).WithMethod(method)

	if c != nil {
		q.WithCookie(c)
	}

	return o.visit(q)
}
