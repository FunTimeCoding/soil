package source_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	collect       func(context.Context) ([]*outcome.Outcome, error)
	clock         *operation_clock.Clock
	metric        *metric.Metric
	logger        *logger.Logger
	mutex         sync.Mutex
	leases        map[string]int
	workloads     map[string]int
	endpoints     map[string]int
	leaseCount    *prometheus.Desc
	workloadCount *prometheus.Desc
	endpointCount *prometheus.Desc
}
