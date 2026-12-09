package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
	"net/url"
)

func (o *Tester) code(
	r *http.Response,
	state string,
) string {
	o.t.Helper()
	location := r.Header.Get("Location")

	if location == "" {
		o.t.Fatalf("no redirect location, status: %d", r.StatusCode)
	}

	parsed, e := url.Parse(location)
	assert.FatalOnError(o.t, e)
	result := parsed.Query().Get(constant.ResponseCode)

	if result == "" {
		o.t.Fatalf("no code in redirect: %s", location)
	}

	assert.String(o.t, state, parsed.Query().Get(constant.StateParameter))

	return result
}
