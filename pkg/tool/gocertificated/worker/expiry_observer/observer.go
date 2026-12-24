package expiry_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	live    func(context.Context) ([]record.Record, error)
	expiry  *prometheus.Desc
	clock   *operation_clock.Clock
	mutex   sync.Mutex
	records []record.Record
}
