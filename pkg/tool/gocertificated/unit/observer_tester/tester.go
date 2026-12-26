package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/endpoint_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Tester struct {
	Observer    *endpoint_observer.Observer
	Reporter    *memory.Memory
	Endpoints   []*served_endpoint.Endpoint
	ListFailure error
	Check       *certificate_check.Check
	Failure     error
	registry    *prometheus.Registry
	t           *testing.T
}
