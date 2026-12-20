package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (o *Tester) Logout(authenticationCookie *http.Cookie) {
	o.t.Helper()
	q := o.Target(constant.EndSessionPath).WithMethod(http.MethodPost)

	if authenticationCookie != nil {
		q.WithCookie(authenticationCookie)
	}

	response := o.Exchange(q)
	errors.PanicClose(response.Body)
	assert.Integer(o.t, http.StatusOK, response.StatusCode)
}
