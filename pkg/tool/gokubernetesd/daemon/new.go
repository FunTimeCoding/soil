package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/option"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/service"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
)

func New(
	x context.Context,
	o *option.Server,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	clusters := o.Clusters()
	guards := map[string]*peer.Guard{}

	for name, c := range clusters {
		guards[name] = peer.New(
			join.Colon(constant.ClusterPeer, name),
			c.Host(),
			c,
			l,
			r,
		)
	}

	forwards := forward_supervisor.New()
	s := service.New(
		clusters,
		guards,
		store.New(d),
		start_time_store.New(d),
		forwards,
		r,
		o.Clock,
		o.ArgocdLocator,
	)

	return &Daemon{
		database: d,
		clusters: clusters,
		guards:   guards,
		forwards: forwards,
		applicationClock: operation_clock.New(
			constant.ApplicationPollClock,
			s.RefreshApplications,
			l,
			r,
			constant.ApplicationPollInterval,
		),
		service:      s,
		modelContext: model_context.New(s, o.Arm, r, t, l),
	}
}
