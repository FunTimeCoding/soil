package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/service"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	l := logger.New(o.t.Context())
	d := connection.New(l, o.Path)
	o.t.Cleanup(func() { errors.PanicClose(d) })
	migrate.AutoMigrate(o.t.Context(), d)
	e := o.embedder()
	o.t.Cleanup(e.Close)
	r := o.reranker()
	o.t.Cleanup(func() { errors.PanicClose(r) })
	c := o.counter()
	o.t.Cleanup(func() { errors.PanicClose(c) })
	g := peer.New(
		constant.EmbedderPeer,
		constant.FixtureEmbedTarget,
		e,
		l,
		o.Reporter,
	)
	o.t.Cleanup(g.Close)
	o.service = service.New(
		o.EmbedModel,
		store.New(d, o.EmbedModel),
		e,
		g,
		r,
		c,
	)

	return o.service
}
