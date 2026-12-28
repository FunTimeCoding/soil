package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/service"
	goraiddConstant "github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"time"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()
	l := logger.New(o.t.Context())
	c := o.client()
	g := peer.New(
		goraiddConstant.Identity.Name(),
		"",
		c,
		l,
		o.Reporter,
	).WithBackoff(5*time.Millisecond, 20*time.Millisecond)
	g.Start(o.t.Context())
	o.t.Cleanup(g.Close)

	return service.New(o.Logs, c, g, func() time.Time { return o.Time }, l)
}
