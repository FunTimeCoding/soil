package flow_tester

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) AdministratorCookie() *http.Cookie {
	o.t.Helper()

	return o.walk(o.Target(webConstant.SignInPath))
}
