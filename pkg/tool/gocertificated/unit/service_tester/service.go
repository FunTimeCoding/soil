package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	"strconv"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	d := lite.NewMemory()
	migrate.AutoMigrate(d)
	o.t.Cleanup(func() { relational.CloseMapper(d) })
	g := peer.New(
		constant.ForgePeer,
		"",
		o.Forge,
		logger.New(o.t.Context()),
		o.Reporter,
	)
	o.t.Cleanup(g.Close)
	o.service = service.New(store.New(d), o.Clock).WithPublisher(
		repository_publisher.New(
			o.Forge,
			strconv.Itoa(constant.FixtureProject),
			constant.PublishBranch,
			constant.FixtureAuthorityDirectory,
			constant.FixtureClusterAuthority,
			constant.FixtureSecretPath,
		),
		g,
	)

	if o.atlas != nil {
		a := peer.New(
			o.atlas.Address(),
			o.atlas.Address(),
			o.atlas,
			logger.New(o.t.Context()),
			o.Reporter,
		)
		o.t.Cleanup(a.Close)
		o.service.WithAtlas(o.atlas, a)
	}

	if o.vault != nil {
		o.ReplaceVault(o.vault)
	}

	return o.service
}
