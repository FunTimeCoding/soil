package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/label_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/listener_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/pod_collector"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/dependency_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/worker/source_observer"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	x context.Context,
	o *option.Atlas,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	n := o.Netbox()
	ng := peer.New(gonetboxdConstant.Identity.Name(), n.Address(), n, l, r)
	k := o.Kubernetes()
	kg := peer.New(constant.SourceKubernetes, k.Address(), k, l, r)
	result := &Daemon{
		database:    d,
		netbox:      n,
		netboxGuard: ng,
		guards:      []*peer.Guard{kg},
		collectors: []atlas.Collector{
			pod_collector.New(k, kg, l),
			label_collector.New(n, ng),
		},
		logger:   l,
		reporter: r,
	}

	if o.Process != nil {
		result.addProcess(o)
	}

	if o.Outpost != nil && len(o.OutpostHosts) > 0 {
		result.addOutposts(o)
	}

	if o.Lease != nil {
		result.addLease(o)
	}

	m := metric.New(y)
	result.service = service.New(
		store.New(d),
		n,
		ng,
		result.collectors,
		result.lease,
		o.Retention,
		m,
	).WithEndpoint(listener_collector.New(k, kg, l))
	result.powerStates = power_state_collector.New(result.service.PowerStates)
	result.dependencies = dependency_collector.New(
		func(y context.Context) ([]*dependency.Dependency, error) {
			return result.service.Dependencies(y, dependency_filter.New())
		},
	)
	y.MustRegister(result.powerStates, result.dependencies)

	if o.Dependency != nil {
		result.addDependency(o)
	}

	result.web = web.New(result.service)
	result.observer = source_observer.New(
		result.service.Collect,
		o.Interval,
		l,
		m,
		r,
	)
	y.MustRegister(result.observer)
	result.server = server.New(result.service, r, t)
	result.modelContext = model_context.New(result.service, r, t, l)

	return result
}
