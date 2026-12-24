package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/option"
	"github.com/funtimecoding/soil/pkg/tool/gogated/server"
	"github.com/funtimecoding/soil/pkg/tool/gogated/service"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
	"github.com/funtimecoding/soil/pkg/tool/gogated/web"
)

func New(
	x context.Context,
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d)
	s := store.New(d)
	signingKey, keyIdentifier, e := s.EnsureSigningKey(x)
	errors.Panic(e)
	errors.Panic(s.SeedAdministrator(x, o.SuperUserMail, o.SuperUserPassword))
	errors.Panic(
		s.SeedAdminClient(
			x,
			o.AdminClientIdentifier,
			o.AdminClientSecret,
			o.Issuer,
		),
	)
	result := &Daemon{
		database:      d,
		authorization: authorizationClient(o).WithReporter(r),
		logger:        l,
		reporter:      r,
	}

	if c := o.Directory(); c != nil {
		result.directory = c
		result.directoryGuard = peer.New(
			constant.DirectoryPeer,
			constant.DirectoryPeer,
			c,
			l,
			r,
		)
	}

	result.service = service.New(
		s,
		signingKey,
		keyIdentifier,
		o.Secret,
		o.Issuer,
		o.SuperUserMail,
		result.directory,
		result.directoryGuard,
	).WithClock(o.Clock)
	result.server = server.New(result.service, r)
	result.web = web.New(result.service, result.authorization, r)
	result.modelContext = model_context.New(result.service, r, t, l)

	return result
}
