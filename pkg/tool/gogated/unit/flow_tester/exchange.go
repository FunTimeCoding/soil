package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (o *Tester) Exchange(q *request.Request) *http.Response {
	o.t.Helper()
	result, e := o.requester.Exchange(o.t.Context(), q.HaltRedirects())
	assert.FatalOnError(o.t, e)

	return result
}
