package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestRequesterCloseDropsIdleConnections(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("counted"))
	r := requester.New(locator.New("unused.example"))
	defer r.Close()
	_, e := r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	r.Close()
	_, e = r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, s.Opened())
}

func TestRequesterCloseDropsTakenPool(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("counted"))
	r := requester.New(locator.New("unused.example")).
		WithPool(stall_client.New().Build())
	defer r.Close()
	_, e := r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	r.Close()
	_, e = r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, s.Opened())
}

func TestRequesterCloseLeavesBorrowedPoolOpen(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("counted"))
	p := stall_client.New().Build()
	defer p.Close()
	r := requester.New(locator.New("unused.example")).WithClient(p.Client())
	defer r.Close()
	_, e := r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	r.Close()
	_, e = r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, s.Opened())
}
