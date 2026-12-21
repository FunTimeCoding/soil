package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (o *Tester) complete(start *Reply) *Reply {
	o.t.Helper()
	assert.Integer(o.t, http.StatusFound, start.Status)
	provider := o.visit(request.Absolute(start.Location))
	assert.Integer(o.t, http.StatusFound, provider.Status)

	return o.visit(
		request.Absolute(provider.Location).WithCookie(
			cookie(start, constant.AuthorizationFlowCookie),
		),
	)
}
