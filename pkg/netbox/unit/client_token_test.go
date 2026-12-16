package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestClientCarriesTokenToItsServer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"count":0,"results":[]}`),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).ChoiceSets(t.Context())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"Token token",
		s.Last().Header.Get(webConstant.AuthorizationHeader),
	)
}

func TestUndecodableAnswerKeepsDecodeReason(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"results":[]}`),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).ChoiceSets(t.Context())
	assert.String(
		t,
		"netbox status 0: no value given for required property count",
		e.Error(),
	)
}
