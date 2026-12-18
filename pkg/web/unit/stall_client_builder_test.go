package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStallClientPlain(t *testing.T) {
	p := stall_client.New().Build()
	defer p.Close()
	assert.Nil(t, p.Transport().TLSClientConfig)
	assert.Duration(t, 30*time.Second, p.Transport().ResponseHeaderTimeout)
	assert.Duration(t, 0, p.Client().Timeout)
}

func TestStallClientUntrusted(t *testing.T) {
	p := stall_client.New().Untrusted().Build()
	defer p.Close()
	assert.True(t, p.Transport().TLSClientConfig.InsecureSkipVerify)
	assert.Duration(t, 30*time.Second, p.Transport().ResponseHeaderTimeout)
}

func TestStallClientLong(t *testing.T) {
	p := stall_client.New().Long().Build()
	defer p.Close()
	assert.Duration(t, 30*time.Minute, p.Transport().ResponseHeaderTimeout)
}

func TestStallClientTimeoutReachesBothViews(t *testing.T) {
	p := stall_client.New().Timeout(5 * time.Second).Build()
	defer p.Close()
	assert.Duration(t, 5*time.Second, p.Client().Timeout)
	assert.Duration(t, 5*time.Second, p.Halting().Timeout)
}

func TestStallClientViewsShareTransport(t *testing.T) {
	p := stall_client.New().Build()
	defer p.Close()
	assert.True(t, p.Client().Transport == p.Transport())
	assert.True(t, p.Halting().Transport == p.Transport())
}

func TestStallClientHaltingStopsAtRedirect(t *testing.T) {
	s := httptest.NewServer(
		http.RedirectHandler("/elsewhere", http.StatusFound),
	)
	defer s.Close()
	p := stall_client.New().Build()
	defer p.Close()
	r, e := p.Halting().Get(s.URL)
	assert.FatalOnError(t, e)
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusFound, r.StatusCode)
}

func TestStallClientCloseDropsIdleConnections(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("counted"))
	p := stall_client.New().Build()
	defer p.Close()
	r := requester_tester.New(t, s.URL).WithClient(p.Client())
	_, e := r.Bytes(t.Context(), request.Get(constant.RootPath))
	assert.FatalOnError(t, e)
	p.Close()
	_, f := r.Bytes(t.Context(), request.Get(constant.RootPath))
	assert.FatalOnError(t, f)
	assert.Integer(t, 2, s.Opened())
}

func TestStallClientAppliesOptions(t *testing.T) {
	p := stall_client.New().Apply(
		stall_client.WithTimeout(5*time.Second),
		stall_client.WithLong(),
		stall_client.WithUntrusted(),
	).Build()
	defer p.Close()
	assert.Duration(t, 5*time.Second, p.Client().Timeout)
	assert.Duration(t, 30*time.Minute, p.Transport().ResponseHeaderTimeout)
	assert.True(t, p.Transport().TLSClientConfig.InsecureSkipVerify)
}

func TestStallClientWithoutOptionsKeepsDefaults(t *testing.T) {
	p := stall_client.New().Apply().Build()
	defer p.Close()
	assert.Duration(t, 0, p.Client().Timeout)
	assert.Duration(t, 30*time.Second, p.Transport().ResponseHeaderTimeout)
}
