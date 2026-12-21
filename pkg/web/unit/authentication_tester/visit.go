package authentication_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
)

func (o *Tester) visit(q *request.Request) *Reply {
	o.t.Helper()
	r := o.Party.Exchange(q)
	defer errors.PanicClose(r.Body)
	b, e := io.ReadAll(r.Body)
	assert.NoError(o.t, e)

	return &Reply{
		Status:   r.StatusCode,
		Location: r.Header.Get("Location"),
		Body:     string(b),
		Cookies:  r.Cookies(),
	}
}
