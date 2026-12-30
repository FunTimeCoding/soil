package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/service"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/worker/seal_observer"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	o *option.Secret,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
	y *prometheus.Registry,
) *Daemon {
	c := o.Source()
	g := peer.New(constant.OpenbaoPeer, c.Address(), c, l, r)
	v := service.New(c, g).WithAuthority(o.AuthorityMount)
	result := &Daemon{
		client:       c,
		guard:        g,
		service:      v,
		modelContext: model_context.New(v, r, t, l),
		observer:     seal_observer.New(c.Health, l, r),
	}
	y.MustRegister(result.observer)
	result.server = server.New(result.service, r, t)

	if o.AuthorityVerifier != nil {
		result.server.WithVerifier(o.AuthorityVerifier())
	}

	return result
}
