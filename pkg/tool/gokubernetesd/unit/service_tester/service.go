package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/service"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
)

func (t *Tester) Service() *service.Service {
	t.t.Helper()

	if t.service != nil {
		return t.service
	}

	l := logger.New(t.t.Context())
	d := relational.Open(l, "", t.litePath)
	t.t.Cleanup(func() { relational.CloseMapper(d) })
	migrate.AutoMigrate(d.WithContext(t.t.Context()))
	guards := map[string]*peer.Guard{}

	for name, c := range t.clusters {
		g := peer.New(
			join.Colon(constant.ClusterPeer, name),
			c.Host(),
			c,
			l,
			t.Reporter,
		)
		t.t.Cleanup(g.Close)
		guards[name] = g
	}

	forwards := forward_supervisor.New()
	t.t.Cleanup(forwards.Close)
	t.service = service.New(
		t.clusters,
		guards,
		store.New(d),
		start_time_store.New(d),
		forwards,
		t.Reporter,
		t.now,
		constant.FixtureArgocdLocator,
	)

	return t.service
}
