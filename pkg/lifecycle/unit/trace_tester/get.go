package trace_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/getsentry/sentry-go"
	"io"
)

func (o *Tester) Get(
	target string,
	trace string,
) string {
	o.t.Helper()
	c := requester.New(locator.NewOrigin(target))
	defer c.Close()
	q := request.Absolute(target)

	if trace != "" {
		q.WithHeader(sentry.SentryTraceHeader, trace)
	}

	r, e := c.Exchange(o.t.Context(), q)
	assert.FatalOnError(o.t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(o.t, f)

	return string(b)
}
