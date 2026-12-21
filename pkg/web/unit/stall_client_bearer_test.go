package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/log_tester"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestStallClientBearerAuthReachesBothViews(t *testing.T) {
	s := upstream_server.New(t)
	p := stall_client.New().BearerAuth("alfa").Build()
	defer p.Close()
	_, e := requester_tester.New(t, s.URL).
		WithClient(p.ExchangeClient()).
		Bytes(t.Context(), request.Get(constant.RootPath))
	assert.NoError(t, e)
	assert.String(
		t,
		"Bearer alfa",
		s.Last().Header.Get(constant.AuthorizationHeader),
	)
	_, f := requester_tester.New(t, s.URL).
		WithClient(p.ManualRedirectClient()).
		Bytes(t.Context(), request.Get(constant.RootPath))
	assert.NoError(t, f)
	assert.Integer(t, 2, s.Count())
	assert.String(
		t,
		"Bearer alfa",
		s.Last().Header.Get(constant.AuthorizationHeader),
	)
}

func TestStallClientVerboseNeverLogsBearer(t *testing.T) {
	s := upstream_server.New(t)
	b := log_tester.Capture(t)
	p := stall_client.New().Verbose().BearerAuth("alfa").Build()
	defer p.Close()
	_, e := requester_tester.New(t, s.URL).
		WithClient(p.ExchangeClient()).
		Bytes(t.Context(), request.Get(constant.RootPath))
	assert.NoError(t, e)
	assert.String(
		t,
		"Bearer alfa",
		s.Last().Header.Get(constant.AuthorizationHeader),
	)
	assert.StringContains(t, "REQUEST:", b.String())
	assert.StringNotContains(t, "alfa", b.String())
}
