package apply_runner

import (
	"github.com/funtimecoding/soil/pkg/face"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	provisionFace "github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/provision/pause_store"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/option"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/types/metric"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/worker/lock_observer"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	o *option.Terraform,
	s *store.Store,
	p *pause_store.Store,
	l *logger.Logger,
	r face.Reporter,
	registry face.ProcessRegistry,
	y *prometheus.Registry,
	k kubernetesFace.KubernetesClient,
	lock *lock_observer.Observer,
	downstream []provisionFace.Downstream,
) *Runner {
	result := &Runner{
		store:              s,
		cloneDirectory:     o.CloneDirectory,
		terraformDirectory: o.TerraformDirectory,
		executable:         o.Executable,
		hostname:           o.Hostname,
		namespace:          o.Namespace,
		started:            time.Now(),
		logger:             l,
		reporter:           r,
		registry:           registry,
		kubernetes:         k,
		lock:               lock,
	}
	result.metrics = metric.New(y)
	result.provision = runner.New(
		runner_option.Option{
			Repository:      o.Repository,
			CloneDirectory:  o.CloneDirectory,
			CopyModes:       o.CopyModes,
			ToolPath:        o.TerraformDirectory,
			ApplyFunction:   result.apply,
			InitFunction:    result.terraformInit,
			CleanupFunction: s.Cleanup,
			ChangeFunction:  result.changes,
			Downstream:      downstream,
			Registry:        registry,
			Runs:            s,
			Pauses:          p,
		},
		l,
		r,
	)

	return result
}
