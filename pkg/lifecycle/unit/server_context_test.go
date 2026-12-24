package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lifecycle/unit/trace_tester"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
	"net/http"
	"testing"
	"time"
)

func TestRequestCarriesServerStartContextWithoutItsCancel(t *testing.T) {
	x, cancel := context.WithCancel(
		context.WithValue(t.Context(), trace_tester.Key{}, "alfa"),
	)
	release := make(chan struct{})
	o := trace_tester.New(t)
	p := o.ServeContext(
		x,
		func(g *guard.Mux) {
			g.Open(
				route.Get("/value"),
				func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					<-release
					v, _ := r.Context().Value(trace_tester.Key{}).(string)
					_, e := fmt.Fprintf(w, "%s %v", v, r.Context().Err())
					errors.Panic(e)
				},
			)
		},
	)
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
		close(release)
	}()
	assert.String(
		t,
		"alfa <nil>",
		o.Get(fmt.Sprintf("http://127.0.0.1:%d/value", p), ""),
	)
}
