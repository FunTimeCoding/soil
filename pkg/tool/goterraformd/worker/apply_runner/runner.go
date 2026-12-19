package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/types/metric"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"time"
)

type Runner struct {
	provision          *runner.Runner
	store              *store.Store
	cloneDirectory     string
	terraformDirectory string
	executable         string
	hostname           string
	namespace          string
	started            time.Time
	logger             *logger.Logger
	reporter           face.Reporter
	registry           face.ProcessRegistry
	metrics            *metric.Metric
	kubernetes         kubernetesFace.KubernetesClient
	lock               *lock_observer.Observer
	pending            *change.Change
}
