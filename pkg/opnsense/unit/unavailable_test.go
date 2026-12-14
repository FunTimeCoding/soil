package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/opnsense/unit/opnsense_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestRestartingOpnsenseIsUnavailable(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithSecure(),
		upstream_server.WithStatus(http.StatusServiceUnavailable),
	)
	_, e := opnsense_tester.New(t, s.URL).Leases(t.Context(), "")
	assert.True(t, unavailable.Is(e))
}
