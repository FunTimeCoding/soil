package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	kubernetes "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/label_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/lease_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/listener_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/pod_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/process_collector"
	atlas "github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/dependency_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/option"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/service"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	gopnsensedConstant "github.com/funtimecoding/soil/pkg/tool/gopnsensed/constant"
	opnsense "github.com/funtimecoding/soil/pkg/tool/gopnsensed/face"
	goprocessdConstant "github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	process "github.com/funtimecoding/soil/pkg/tool/goprocessd/face"
	"github.com/prometheus/client_golang/prometheus"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	c := collector_tester.New(t)
	n := c.NetboxClient()
	k := mock_client.New()
	p := c.ProcessClient()
	d := c.LeaseClient()
	r := memory.New()
	l := logger.New(t.Context())
	o := option.New()
	o.LitePath = filepath.Join(t.TempDir(), "atlas.db")
	o.Retention = constant.FixtureRetention
	o.Interval = constant.FixtureInterval
	o.ProcessHost = constant.FixtureVirtualMachineNode
	o.Netbox = func() netbox.Client { return n }
	o.Kubernetes = func() kubernetes.KubernetesClient { return k }
	o.Process = func() process.Client { return p }
	o.Lease = func() opnsense.Client { return d }
	m := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(m)
	t.Cleanup(func() { relational.CloseMapper(m) })
	ng := guard(t, gonetboxdConstant.Identity.Name(), n.Address(), n, l, r)
	kg := guard(t, constant.SourceKubernetes, k.Address(), k, l, r)
	pg := guard(t, goprocessdConstant.Identity.Name(), p.Address(), p, l, r)
	dg := guard(t, gopnsensedConstant.Identity.Name(), d.Address(), d, l, r)
	s := store.New(m)
	y := prometheus.NewRegistry()
	v := service.New(
		s,
		n,
		ng,
		[]atlas.Collector{
			pod_collector.New(k, kg, l),
			label_collector.New(n, ng),
			process_collector.New(p, pg, o.ProcessHost),
		},
		lease_collector.New(d, dg),
		o.Retention,
		metric.New(y),
	).WithEndpoint(listener_collector.New(k, kg, l))
	powerStates := power_state_collector.New(v.PowerStates)
	dependencies := dependency_collector.New(
		func(x context.Context) ([]*dependency.Dependency, error) {
			return v.Dependencies(x, dependency_filter.New())
		},
	)
	y.MustRegister(powerStates, dependencies)
	powerStates.Start(t.Context())
	dependencies.Start(t.Context())
	t.Cleanup(powerStates.Close)
	t.Cleanup(dependencies.Close)

	return &Tester{
		Option:     o,
		Service:    v,
		Store:      s,
		Registry:   y,
		Netbox:     n,
		Kubernetes: k,
		Lease:      d,
		Process:    p,
		Reporter:   r,
		test:       t,
	}
}
