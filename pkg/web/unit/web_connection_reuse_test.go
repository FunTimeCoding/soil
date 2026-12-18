package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestConnectionReuse(t *testing.T) {
	var opened atomic.Int64
	s := httptest.NewUnstartedServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				_, e := w.Write([]byte("connection-reuse-payload"))
				errors.PanicOnError(e)
			},
		),
	)
	s.Config.ConnState = func(
		_ net.Conn,
		c http.ConnState,
	) {
		if c == http.StateNew {
			opened.Add(1)
		}
	}
	s.Start()
	defer s.Close()
	p := stall_client.New().Build()
	defer p.Close()
	r := requester_tester.New(t, s.URL).WithClient(p.Client())

	for range 4 {
		b, e := r.Bytes(t.Context(), request.Get(constant.RootPath))
		assert.FatalOnError(t, e)
		assert.String(t, "connection-reuse-payload", string(b))
	}

	assert.Integer(t, int64(1), opened.Load())
}
