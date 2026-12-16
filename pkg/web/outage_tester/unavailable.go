package outage_tester

import (
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (o *Tester) Unavailable() error {
	o.t.Helper()

	return refusal.NewTable().Classify(
		http.StatusServiceUnavailable,
		"list issues: 503 Service Unavailable",
	)
}
