package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/route"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestShutdownEndsOpenStreamBeforeReturning(t *testing.T) {
	p := system.FindUnusedPort(19500)
	var serving atomic.Int32
	n := notifier.New()
	l := lifecycle.New(logger.New(context.Background())).WithServer(
		server.New(
			identity.Example(),
			option.New(fmt.Sprintf("127.0.0.1:%d", p), "token"),
			memory.New(),
			func(g *guard.Mux) {
				g.Open(
					route.Get("/stream"),
					func(
						w http.ResponseWriter,
						r *http.Request,
					) {
						serving.Add(1)
						defer serving.Add(-1)
						layout.HandleRequestServerSideEvent(
							n,
							func(
								w http.ResponseWriter,
								f http.Flusher,
								_ *http.Request,
								_ *stream_event.Event,
							) {
								f.Flush()
							},
						)(w, r)
					},
				)
			},
		).WithShutdownTimeout(webConstant.ShutdownTestTimeout),
	)
	l.Run(t.Context())
	assert.Listen(t, p)
	o := stall_client.New().Build()
	defer o.Close()
	response, e := o.ExchangeClient().Get(
		fmt.Sprintf("http://127.0.0.1:%d/stream", p),
	)
	assert.NoError(t, e)
	defer errors.PanicClose(response.Body)
	copied := make(chan error, 1)
	go func() {
		_, f := io.Copy(io.Discard, response.Body)
		copied <- f
	}()

	for serving.Load() == 0 {
		time.Sleep(time.Millisecond)
	}

	started := time.Now()
	l.Close()
	assert.True(t, time.Since(started) < webConstant.ShutdownTestTimeout/2)
	assert.Integer(t, 0, int(serving.Load()))

	if f := <-copied; f != nil {
		t.Logf("stream ended: %v", f)
	}
}
