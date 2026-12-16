package outage_tester

import (
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
)

func (o *Tester) Relayed() error {
	o.t.Helper()

	return refusal.New(
		"post report",
		upstream_server.Answered(o.t, http.StatusServiceUnavailable),
		[]byte(`{"error":"roster unreachable"}`),
	)
}
