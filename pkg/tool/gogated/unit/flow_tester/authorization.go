package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
	"net/http/httptest"
)

func (o *Tester) Authorization(a face.Authorizer) string {
	o.t.Helper()
	q := httptest.NewRequest(http.MethodGet, webConstant.RootPath, nil)
	assert.FatalOnError(o.t, a.Authorize(q))

	return q.Header.Get(webConstant.AuthorizationHeader)
}
