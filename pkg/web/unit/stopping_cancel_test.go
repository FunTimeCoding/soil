package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"github.com/funtimecoding/soil/pkg/web/unit/cancel_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStoppingCancelEndsRequestOnStop(t *testing.T) {
	done := make(chan struct{})
	seen := make(chan error, 1)
	h := stopping.Middleware(done)(cancel_tester.Waiter(seen))
	go h.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	close(done)
	assert.ErrorIs(t, <-seen, context.Canceled)
}

func TestStoppingCancelLeavesRequestOutsideServer(t *testing.T) {
	seen := make(chan error, 1)
	cancel_tester.Waiter(seen).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, constant.RootPath, nil),
	)
	assert.FatalOnError(t, <-seen)
}
