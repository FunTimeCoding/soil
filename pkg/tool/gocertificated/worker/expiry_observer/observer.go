package expiry_observer

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	live    func() ([]record.Record, error)
	expiry  *prometheus.Desc
	clock   *operation_clock.Clock
	mutex   sync.Mutex
	records []record.Record
}
