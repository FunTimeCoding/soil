package issue_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/issue_count"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	counts func(context.Context) ([]*issue_count.Count, error)
	issues *prometheus.Desc
	scope  *cancel_scope.Scope
}
