package observer_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/worker/endpoint_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	p := served_endpoint.New("alfa.example", 8443)
	p.Certificate = "bravo"
	p.CertificateNamespace = "charlie"
	result := &Tester{
		Reporter:  memory.New(),
		Endpoints: []*served_endpoint.Endpoint{p},
		Check:     certificate_check.NewCheck("alfa.example", 8443, "", ""),
		registry:  prometheus.NewRegistry(),
		t:         t,
	}
	result.Observer = endpoint_observer.New(
		func(context.Context) ([]*served_endpoint.Endpoint, error) {
			return result.Endpoints, result.ListFailure
		},
		func(
			context.Context,
			*served_endpoint.Endpoint,
		) (*certificate_check.Check, error) {
			return result.Check, result.Failure
		},
		time.Minute,
		logger.New(t.Context()),
		result.Reporter,
	)
	t.Cleanup(result.Observer.Close)
	result.registry.MustRegister(result.Observer)

	return result
}
