package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/mock_worker"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"io"
	"net/http"
	"testing"
)

func TestRunWorkerStartOrder(t *testing.T) {
	var log []string
	owned := lifecycle.New(
		logger.New(context.Background()),
	).WithWorker(mock_worker.New("a", &log)).WithWorker(
		mock_worker.New("b", &log),
	).WithWorker(
		mock_worker.New("c", &log),
	)
	defer owned.Close()
	owned.Run(t.Context())
	assert.Count(t, 3, log)
	assert.String(t, "start:a", log[0])
	assert.String(t, "start:b", log[1])
	assert.String(t, "start:c", log[2])
}

func TestStopWorkerReverseOrder(t *testing.T) {
	var log []string
	l := lifecycle.New(logger.New(context.Background())).
		WithWorker(mock_worker.New("a", &log)).
		WithWorker(mock_worker.New("b", &log)).
		WithWorker(mock_worker.New("c", &log))
	l.Run(t.Context())
	log = nil
	l.Close()
	assert.Count(t, 3, log)
	assert.String(t, "stop:c", log[0])
	assert.String(t, "stop:b", log[1])
	assert.String(t, "stop:a", log[2])
}

func TestRunEmpty(t *testing.T) {
	owned := lifecycle.New(logger.New(context.Background()))
	defer owned.Close()
	owned.Run(t.Context())
}

func TestStopEmpty(t *testing.T) {
	lifecycle.New(logger.New(context.Background())).Close()
}

func TestRunServerResponds(t *testing.T) {
	p, n := system.ClaimPort()
	l := lifecycle.New(logger.New(context.Background())).WithServer(
		server.New(
			identity.Example(),
			option.New(""),
			memory.New(),
			func(_ *guard.Mux) {},
		).WithListener(n),
	)
	l.Run(t.Context())
	defer l.Close()
	o := stall_client.New().Build()
	defer o.Close()
	c := o.ExchangeClient()
	assert.Listen(t, p)
	assert.HTTPStatus(
		t,
		c,
		fmt.Sprintf("http://localhost:%d/health", p),
		http.StatusOK,
	)
}

func TestRunServerVersion(t *testing.T) {
	p, n := system.ClaimPort()
	l := lifecycle.New(logger.New(context.Background())).WithServer(
		server.New(
			identity.Example(),
			option.New(""),
			memory.New(),
			func(_ *guard.Mux) {},
		).WithListener(n),
	)
	l.Run(t.Context())
	defer l.Close()
	o := stall_client.New().Build()
	defer o.Close()
	assert.Listen(t, p)
	target := fmt.Sprintf("http://localhost:%d/version", p)
	r := requester.New(locator.NewOrigin(target)).WithClient(o.ExchangeClient())
	defer r.Close()
	response, f := r.Exchange(t.Context(), request.Absolute(target))
	assert.NoError(t, f)
	defer errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	b, e := io.ReadAll(response.Body)
	errors.Panic(e)
	assert.StringContains(t, `"commit_date"`, string(b))
	assert.StringContains(t, "example", string(b))
}

func TestStopServerShutsDown(t *testing.T) {
	p, n := system.ClaimPort()
	l := lifecycle.New(logger.New(context.Background())).WithServer(
		server.New(
			identity.Example(),
			option.New(""),
			memory.New(),
			func(_ *guard.Mux) {},
		).WithListener(n),
	)
	l.Run(t.Context())
	assert.Listen(t, p)
	l.Close()
	assert.NotListen(t, p)
}

func TestRunServerMiddleware(t *testing.T) {
	p := system.FindUnusedPort(19300)
	l := lifecycle.New(logger.New(context.Background())).WithServer(
		server.New(
			identity.Example(),
			option.New(fmt.Sprintf(":%d", p)),
			memory.New(),
			func(_ *guard.Mux) {},
		).WithMiddleware(
			func(h http.Handler) http.Handler {
				return http.HandlerFunc(
					func(
						w http.ResponseWriter,
						r *http.Request,
					) {
						w.Header().Set("X-Test", "middleware")
						h.ServeHTTP(w, r)
					},
				)
			},
		),
	)
	l.Run(t.Context())
	defer l.Close()
	o := stall_client.New().Build()
	defer o.Close()
	c := o.ExchangeClient()
	assert.Listen(t, p)
	r, e := c.Get(fmt.Sprintf("http://localhost:%d/health", p))
	assert.NoError(t, e)
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.String(t, "middleware", r.Header.Get("X-Test"))
}

func TestRunMixedOrder(t *testing.T) {
	var log []string
	p, n := system.ClaimPort()
	l := lifecycle.New(
		logger.New(context.Background()),
	).WithWorker(mock_worker.New("a", &log)).WithServer(
		server.New(
			identity.Example(),
			option.New(""),
			memory.New(),
			func(_ *guard.Mux) {
				log = append(log, "start:server")
			},
		).WithListener(n),
	).WithWorker(mock_worker.New("b", &log))
	l.Run(t.Context())
	assert.Count(t, 3, log)
	assert.String(t, "start:a", log[0])
	assert.String(t, "start:server", log[1])
	assert.String(t, "start:b", log[2])
	assert.Listen(t, p)
	log = nil
	l.Close()
	assert.Count(t, 2, log)
	assert.String(t, "stop:b", log[0])
	assert.String(t, "stop:a", log[1])
}
