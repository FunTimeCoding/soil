package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) FlowCookie(r *Reply) *http.Cookie {
	o.t.Helper()
	result := cookie(r, constant.AuthorizationFlowCookie)

	if result == nil {
		o.t.Fatal("no flow cookie")
	}

	return result
}
