package endpoint_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	list  func(context.Context) ([]*served_endpoint.Endpoint, error)
	check func(
		context.Context,
		*served_endpoint.Endpoint,
	) (*certificate_check.Check, error)
	expiry    *prometheus.Desc
	verified  *prometheus.Desc
	answered  *prometheus.Desc
	clock     *operation_clock.Clock
	endpoints []*served_endpoint.Endpoint
	mutex     sync.Mutex
	readings  []*reading
}
