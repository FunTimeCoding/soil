package success_collector

import (
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	store  *store.Store
	scopes func() []string
	last   *prometheus.Desc
	scope  *cancel_scope.Scope
}
