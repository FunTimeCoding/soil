package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/service"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
)

func (s *Server) Service() *service.Service {
	s.t.Helper()

	if s.service != nil {
		return s.service
	}

	o := s.option
	m := s.Database()
	migrate.AutoMigrate(m)
	s.store = store.New(m)
	signingKey, keyIdentifier, e := s.store.EnsureSigningKey(s.t.Context())
	assert.NoError(s.t, e)
	assert.NoError(
		s.t,
		s.store.SeedAdministrator(
			s.t.Context(),
			o.SuperUserMail,
			o.SuperUserPassword,
		),
	)
	assert.NoError(
		s.t,
		s.store.SeedAdminClient(
			s.t.Context(),
			o.AdminClientIdentifier,
			o.AdminClientSecret,
			o.Issuer,
		),
	)
	var g *peer.Guard

	if s.directory != nil {
		g = peer.New(
			constant.DirectoryPeer,
			constant.DirectoryPeer,
			s.directory,
			logger.New(s.t.Context()),
			s.Reporter,
		)
		s.t.Cleanup(g.Close)
	}

	s.service = service.New(
		s.store,
		signingKey,
		keyIdentifier,
		o.Secret,
		o.Issuer,
		o.SuperUserMail,
		s.directory,
		g,
	).WithClock(o.Clock)

	return s.service
}
