package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"sync"
	"time"
)

type Client struct {
	results         map[string]*query_result.Result
	floats          map[string]float64
	failures        map[string]error
	selected        map[string][]*selector.Selector
	targetsMetadata []v1.MetricMetadata
	metadata        map[string][]v1.Metadata
	rules           []*rule.Rule
	status          v1.RuntimeinfoResult
	moments         []time.Time
	mutex           sync.Mutex
	Failure         error
	Closed          int
}
