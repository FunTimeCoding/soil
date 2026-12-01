package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lifecycle/unit/trace_tester"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/getsentry/sentry-go"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIncomingTraceIsOnRequestHub(t *testing.T) {
	p := trace_tester.New(t).Serve(
		func(g *guard.Mux) {
			g.Open(
				"GET /trace",
				func(
					w http.ResponseWriter,
					q *http.Request,
				) {
					if h := sentry.GetHubFromContext(q.Context()); h != nil {
						writer.Print(w, "%s", h.GetTraceparent())
					}
				},
			)
		},
	)
	locator := fmt.Sprintf("http://localhost:%d/trace", p)
	continued := trace_tester.New(t).Get(
		locator,
		"0123456789abcdef0123456789abcdef-0123456789abcdef-1",
	)
	assert.Prefix(t, "0123456789abcdef0123456789abcdef-", continued)
	fresh := trace_tester.New(t).Get(locator, "")
	assert.True(t, fresh != "")
	assert.StringNotContains(t, "0123456789abcdef0123456789abcdef", fresh)
}

func TestOutgoingRequestCarriesIncomingTrace(t *testing.T) {
	var seen string
	d := httptest.NewServer(
		http.HandlerFunc(
			func(
				_ http.ResponseWriter,
				q *http.Request,
			) {
				seen = q.Header.Get(sentry.SentryTraceHeader)
			},
		),
	)
	defer d.Close()
	o := stall_client.New().Traced().Build()
	defer o.Close()
	call := requester.New(locator.NewOrigin(d.URL)).WithClient(o.Client())
	defer call.Close()
	p := trace_tester.New(t).Serve(
		func(g *guard.Mux) {
			g.Open(
				"GET /call",
				func(
					_ http.ResponseWriter,
					q *http.Request,
				) {
					r, e := call.Exchange(
						request.Absolute(d.URL).WithContext(q.Context()),
					)
					errors.PanicOnError(e)
					errors.PanicClose(r.Body)
				},
			)
		},
	)
	trace_tester.New(t).Get(
		fmt.Sprintf("http://localhost:%d/call", p),
		"0123456789abcdef0123456789abcdef-0123456789abcdef-1",
	)
	assert.Prefix(t, "0123456789abcdef0123456789abcdef-", seen)
}
