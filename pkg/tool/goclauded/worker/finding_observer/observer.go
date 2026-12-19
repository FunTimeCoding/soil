package finding_observer

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	findings func() ([]*finding.Finding, error)
	count    *prometheus.Desc
	clock    *operation_clock.Clock
	mutex    sync.Mutex
	counts   map[string]float64
}
