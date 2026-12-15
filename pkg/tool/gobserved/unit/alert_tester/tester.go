package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"net/url"
	"testing"
	"time"
)

type Tester struct {
	Reporter   *memory.Memory
	Asked      []url.Values
	instances  map[string]*Clients
	service    *alert.Service
	records    *store.Store
	recording  *recorder.Recorder
	metric     *metric.Service
	log        *log.Service
	clock      func() time.Time
	userDetail face.UserDetail
	known      face.KnownUsers
	t          *testing.T
}
