package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) UserCookie(r *Reply) *http.Cookie {
	o.t.Helper()
	result := cookie(r, constant.AuthorizationUserCookie)

	if result == nil {
		o.t.Fatal("no user cookie")
	}

	return result
}
