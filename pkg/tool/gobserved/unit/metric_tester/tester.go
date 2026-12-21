package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set/mock_usage_source"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"testing"
	"time"
)

type Tester struct {
	instances  map[string]*mock_client.Client
	Reporter   *memory.Memory
	Source     *mock_usage_source.Source
	own        []string
	favourites []string
	Clock      func() time.Time
	service    *metric.Service
	t          *testing.T
}
