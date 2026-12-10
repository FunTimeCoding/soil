package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestRawRequestCarriesTokenToItsServer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"results":[]}`),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).ChoiceSets(t.Context())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"Token token",
		s.Last().Header.Get(webConstant.Authorization),
	)
}
