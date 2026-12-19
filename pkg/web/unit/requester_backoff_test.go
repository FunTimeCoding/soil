package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/unit/cancelling_transport"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestCancelledCallStopsWaitingOutRetryDelay(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusServiceUnavailable),
		upstream_server.WithHeader(
			http.Header{constant.RetryDelayHeader: {"30"}},
		),
	)
	r := requester.NewAbsolute()
	t.Cleanup(r.Close)
	x, cancel := context.WithCancel(t.Context())
	returned := make(chan error, 1)
	go func() {
		_, e := r.Bytes(x, request.Absolute(s.URL))
		returned <- e
	}()
	assert.Eventually(t, func() bool { return s.Count() == 1 })
	cancel()
	var e error
	assert.Eventually(
		t,
		func() bool {
			select {
			case e = <-returned:
				return true
			default:
				return false
			}
		},
	)
	assert.True(t, errors.Canceled(e))
}

func TestCallCancelledBeforeRetryableAnswerArrivesReturnsCancellation(
	t *testing.T,
) {
	x, cancel := context.WithCancel(t.Context())
	p := cancelling_transport.New(http.StatusServiceUnavailable, cancel)
	r := requester.NewAbsolute().WithClient(p.Client())
	t.Cleanup(r.Close)
	_, e := r.Bytes(x, request.Absolute("http://upstream.test/"))
	assert.True(t, errors.Canceled(e))
	assert.Integer(t, 1, p.Trips())
}
