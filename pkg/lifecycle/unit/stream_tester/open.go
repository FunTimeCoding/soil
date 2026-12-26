package stream_tester

import (
	"crypto/tls"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"net/http"
)

func (o *Tester) Open() *http.Response {
	o.t.Helper()
	p, n := system.ClaimPort()
	scheme := "http"
	b := stall_client.New()

	if o.secure {
		c := certificate_tester.New(o.t)
		i := c.Configuration()
		i.NextProtos = []string{"h2", "http/1.1"}
		n = tls.NewListener(n, i)
		b = b.Trust(c.Roots())
		scheme = "https"
	}

	s := server.New(identity.Example(), option.New(""), o.Reporter, o.mount).
		WithListener(n).
		WithMiddleware(o.wrap...).
		WithHeaderTimeout(constant.FixtureStreamLimit).
		WithShutdownTimeout(webConstant.ShutdownTestTimeout)

	if o.protected {
		s.WithProtected().WithWriteTimeout(constant.FixtureStreamLimit)
	}

	l := lifecycle.New(logger.New(o.t.Context())).WithServer(s)
	l.Run(o.t.Context())
	o.t.Cleanup(l.Close)
	client := b.Build()
	o.t.Cleanup(client.Close)
	result, e := client.StreamClient().Get(
		fmt.Sprintf("%s://127.0.0.1:%d/stream", scheme, p),
	)
	assert.NoError(o.t, e)
	o.t.Cleanup(func() { errors.LogClose(result.Body) })

	return result
}
